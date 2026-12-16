package game

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/pridkett/doorgames-common/door"
)

func TestInstructionsANSINavigation(t *testing.T) {
	var out bytes.Buffer
	// Scroll a line, return, page forward and back, and jump to each end.
	keys := "\x1b[B\x1b[A\x1b[6~\x1b[5~\x1b[F\x1b[H\rX"
	g := documentTestGame(t, keys, &out)
	g.instructions()
	if key := g.getkey(); key != "X" {
		t.Fatalf("next prompt got %q", key)
	}

	output := out.String()
	for _, text := range []string{"WELCOME TO THE ADVENTURE", "mature subject matter", "GOOD LUCK AND HAPPY GAMING"} {
		if !strings.Contains(output, text) {
			t.Errorf("instructions did not display %q", text)
		}
	}
	if strings.Contains(output, "RIPTERM 2.0") || strings.Contains(output, "LORDRIP2") {
		t.Fatal("instructions contain the obsolete RIPterm notice")
	}
	rows := regexp.MustCompile(`Lines (\d+)-\d+ of \d+`).FindAllStringSubmatch(output, -1)
	if len(rows) != 7 || rows[0][1] != "1" || rows[1][1] != "2" || rows[2][1] != "1" ||
		rows[3][1] == "1" || rows[4][1] != "1" || rows[5][1] == "1" || rows[6][1] != "1" {
		t.Fatalf("unexpected scroll positions: %v", rows)
	}
}

func TestInstructionsKittyNavigation(t *testing.T) {
	// At 80x24 the second button is under column 30, row 24.
	page := "\x1b[<0;30;24M"
	wheel := "\x1b[<65;10;10M\x1b[<64;10;10M"
	back := "\x1b[<0;10;24M"
	g := documentTestGame(t, page+page+wheel+back+"X", io.Discard)
	g.illustrated = true
	g.showLocation(realmGate)

	var frames [][]byte
	paint := g.con.refreshScene
	g.con.refreshScene = func() {
		if g.con.sceneDirty {
			frames = append(frames, bytes.Clone(g.illustration.Text.Pix))
		}
		paint()
	}
	g.instructions()
	if len(frames) != 5 {
		t.Fatalf("got %d instruction frames, want 5", len(frames))
	}
	for _, i := range []int{1, 3} {
		if bytes.Equal(frames[0], frames[i]) {
			t.Errorf("frame %d did not scroll forward", i)
		}
	}
	for _, i := range []int{2, 4} {
		if !bytes.Equal(frames[0], frames[i]) {
			t.Errorf("frame %d did not return to the first page", i)
		}
	}
	if key := g.getkey(); key != "X" {
		t.Fatalf("next prompt got %q", key)
	}
}

func TestDocumentClassicRIPNavigation(t *testing.T) {
	frames := forestFrames(t, "W1", "\x1b[6~\x1b[5~\r", func(g *Game) {
		doc := parseInstructions(strings.Split("# Manual\n\n"+
			strings.Repeat("First section.\n\n", 20)+strings.Repeat("Final section.\n\n", 15), "\n"))
		g.viewDocument(doc)
	})
	if len(frames) != 3 {
		t.Fatalf("got %d RIP frames, want 3", len(frames))
	}
	if bytes.Equal(frames[0].Pix, frames[1].Pix) {
		t.Fatal("RIP page did not advance")
	}
	if !bytes.Equal(frames[0].Pix, frames[2].Pix) {
		t.Fatal("RIP page did not return")
	}
}

func TestInstructionsReadOperatorText(t *testing.T) {
	doc := parseInstructions([]string{"`.  `2The `0custom `2rules"})
	if doc.Title != "Instructions" || len(doc.Lines) != 1 {
		t.Fatalf("custom document: %+v", doc)
	}
	wrapped := doc.Wrap(9)
	var out bytes.Buffer
	sess, err := door.Open(door.Local("Reader"), strings.NewReader(""), &out, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	c := NewConsole(sess)
	for _, line := range wrapped {
		c.writeDocumentLine(line)
		c.Print("\r\n")
	}
	c.Flush()
	if len(wrapped) != 3 || !strings.Contains(out.String(), "\x1b[0;1;32;40mcustom") ||
		!strings.Contains(out.String(), "\x1b[0;32;40mrules") {
		t.Fatalf("custom text lost wrapping or colors: %q", out.String())
	}
}

func documentTestGame(t *testing.T, keys string, out io.Writer) *Game {
	t.Helper()
	sess, err := door.Open(door.Local("Reader"), strings.NewReader(keys), out, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sess.Close() })
	g := New(t.TempDir(), sess)
	g.buildTxtIndex()
	return g
}

func TestStoryOpensAboutAndReturnsToTitle(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "S2\x1b\x1bQ", &out)
	g.state = &State{}
	if ch := g.introMenu(); ch != "Q" {
		t.Fatalf("title selection = %q", ch)
	}
	output := out.String()
	for _, want := range []string{
		"Halloween", "By Seth A. Robinson, 1994", "About LORD", "Go edition",
		"\x1b]8;;https://github.com/pridkett/lord\x07",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("title navigation did not render %q", want)
		}
	}
	if strings.Contains(output, "You have pressed") {
		t.Fatal("story displayed the old introductory prompt")
	}
}

func TestMarkdownDocumentReferences(t *testing.T) {
	doc := markdownReading("Reader", "# Read me\n\n**Bold**, *emphasis*, and `code`.\\\n"+
		"Second line.\n\n1. First\n2. Second\n\n> Quoted text\n\n"+
		"[Jump][contents] [Instructions](lord:instructions) [Code repository](https://github.com/pridkett/lord)\n\n"+
		"## Contents\n\n[contents]: #contents\n")
	if doc.Title != "Read me" || len(doc.links) != 3 || doc.headings["contents"] == 0 {
		t.Fatalf("document title, links or anchor missing: %+v", doc)
	}
	want := []string{"Bold, emphasis, and code.", "Second line.", "1. First", "2. Second", "> Quoted text"}
	var output strings.Builder
	for _, line := range doc.Wrap(76) {
		output.WriteString(line.String() + "\n")
	}
	for _, text := range want {
		if !strings.Contains(output.String(), text) {
			t.Errorf("Markdown did not render %q: %s", text, output.String())
		}
	}
	if externalDocumentURL("javascript:alert(1)") != "" || externalDocumentURL("https://example.com/\x1b") != "" {
		t.Fatal("accepted an invalid terminal hyperlink")
	}
}

func TestInstructionsPrintablePaging(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "nP N\r", &out)
	g.instructions()
	for _, want := range []string{"N/Space: Next", "P: Prev", "WELCOME TO THE ADVENTURE", "mature subject matter", "GOOD LUCK AND HAPPY GAMING"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Count(out.String(), "WELCOME TO THE ADVENTURE") != 2 {
		t.Error("P did not return to first page")
	}
}
