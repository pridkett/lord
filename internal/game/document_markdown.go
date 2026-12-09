package game

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/pridkett/doorgames-common/screen"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/text/encoding/charmap"
)

const documentReferenceAttr = 11

type readingDocument struct {
	screen.Document
	links    []string
	headings map[string]int
}

func markdownReading(title, source string) readingDocument {
	md := goldmark.New(goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	r := markdownReadingLayout{
		readingDocument: readingDocument{Document: screen.Document{Title: title}, headings: make(map[string]int)},
		source:          []byte(source),
	}
	root := md.Parser().Parse(text.NewReader(r.source))
	first := root.FirstChild()
	if heading, ok := first.(*ast.Heading); ok && heading.Level == 1 {
		r.Title = documentText(string(heading.Text(r.source)))
		first = first.NextSibling()
	}
	for node := first; node != nil; node = node.NextSibling() {
		r.block(node, "")
	}
	return r.readingDocument
}

type markdownReadingLayout struct {
	readingDocument
	source []byte
}

func (r *markdownReadingLayout) block(node ast.Node, prefix string) {
	switch n := node.(type) {
	case *ast.Heading:
		r.space()
		if id, ok := n.AttributeString("id"); ok {
			r.headings[string(id.([]byte))] = len(r.Lines)
		}
		r.paragraph(n, prefix, 14)
	case *ast.Paragraph:
		r.space()
		r.paragraph(n, prefix, 7)
	case *ast.TextBlock:
		r.paragraph(n, prefix, 7)
	case *ast.List:
		r.space()
		number := n.Start
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			bullet := "- "
			if n.IsOrdered() {
				bullet = strconv.Itoa(number) + ". "
				number++
			}
			for item := child.FirstChild(); item != nil; item = item.NextSibling() {
				r.block(item, prefix+bullet)
				bullet = "  "
			}
		}
	case *ast.Blockquote:
		r.space()
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			r.block(child, prefix+"> ")
		}
	case *ast.CodeBlock, *ast.FencedCodeBlock:
		r.space()
		for segment := range node.Lines().Len() {
			line := node.Lines().At(segment)
			r.Lines = append(r.Lines, screen.DocumentLine{{Text: prefix + "  " + documentText(strings.TrimRight(string(line.Value(r.source)), "\r\n")), Attr: 10}})
		}
	case *ast.ThematicBreak:
		r.space()
		r.Lines = append(r.Lines, screen.DocumentLine{{Text: "---", Attr: 14}})
	}
}

func (r *markdownReadingLayout) space() {
	if len(r.Lines) > 0 && len(r.Lines[len(r.Lines)-1]) > 0 {
		r.Lines = append(r.Lines, nil)
	}
}

func (r *markdownReadingLayout) paragraph(node ast.Node, prefix string, attr byte) {
	var line screen.DocumentLine
	r.add(&line, prefix, attr)
	r.inline(node, &line, attr)
	r.Lines = append(r.Lines, line)
}

func (r *markdownReadingLayout) inline(parent ast.Node, line *screen.DocumentLine, attr byte) {
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		switch n := node.(type) {
		case *ast.Text:
			raw := n.Value(r.source)
			if !n.IsRaw() {
				raw = util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(raw)))
			}
			r.add(line, string(raw), attr)
			if n.HardLineBreak() {
				r.Lines = append(r.Lines, *line)
				*line = nil
			} else if n.SoftLineBreak() {
				r.add(line, " ", attr)
			}
		case *ast.String:
			r.add(line, string(n.Value), attr)
		case *ast.Emphasis:
			r.inline(n, line, pick(n.Level > 1, byte(15), byte(10)))
		case *ast.CodeSpan:
			r.inline(n, line, 10)
		case *ast.Link:
			r.inline(n, line, documentLinkLabelAttr)
			r.link(line, string(n.Destination))
		case *ast.AutoLink:
			r.add(line, string(n.Label(r.source)), documentLinkLabelAttr)
			r.link(line, string(n.URL(r.source)))
		case *ast.Image:
			r.inline(n, line, 7)
		}
	}
}

func (r *markdownReadingLayout) add(line *screen.DocumentLine, value string, attr byte) {
	if value != "" {
		*line = append(*line, screen.DocumentSpan{Text: documentText(value), Attr: attr})
	}
}

func (r *markdownReadingLayout) link(line *screen.DocumentLine, target string) {
	if externalDocumentURL(target) == "" && !strings.HasPrefix(target, "#") && !strings.HasPrefix(target, "lord:") {
		return
	}
	r.links = append(r.links, target)
	r.add(line, " ", 7)
	r.add(line, fmt.Sprintf("[%d]", len(r.links)), documentReferenceAttr)
}

func externalDocumentURL(target string) string {
	for i := range len(target) {
		if target[i] <= ' ' || target[i] >= 127 {
			return ""
		}
	}
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return ""
	}
	return u.String()
}

func documentText(s string) string {
	var text strings.Builder
	for _, r := range s {
		if r == '\t' {
			text.WriteString("    ")
			continue
		}
		if r < ' ' || r == 127 {
			continue
		}
		if b, ok := charmap.CodePage437.EncodeRune(r); ok {
			text.WriteByte(b)
		} else {
			text.WriteByte('?')
		}
	}
	return text.String()
}

const documentLinkLabelAttr = 13

func (doc readingDocument) linkAt(line screen.DocumentLine, col int) string {
	for i, span := range line {
		col -= len(span.Text)
		if col < 0 {
			return doc.spanLink(line, i)
		}
	}
	return ""
}

func (doc readingDocument) spanLink(line screen.DocumentLine, i int) string {
	if line[i].Attr == documentLinkLabelAttr && i+2 < len(line) && line[i+1].Text == " " {
		i += 2
	}
	ref := line[i]
	if ref.Attr != documentReferenceAttr || !strings.HasPrefix(ref.Text, "[") || !strings.HasSuffix(ref.Text, "]") {
		return ""
	}
	n, err := strconv.Atoi(ref.Text[1 : len(ref.Text)-1])
	if err != nil || n < 1 || n > len(doc.links) {
		return ""
	}
	return doc.links[n-1]
}
