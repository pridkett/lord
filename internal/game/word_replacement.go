package game

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// BADWORDS.DAT in LORD 4.07 uses one word|replacement pair per line.
func (g *Game) loadWordReplacements() {
	lines, _ := readLines(g.gamedir("BADWORDS.DAT"))
	g.wordReplacements = make(map[string]string, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		word, replacement, ok := strings.Cut(line, "|")
		word = strings.TrimSpace(word)
		if !ok || word == "" || strings.TrimSpace(replacement) == "" ||
			slices.ContainsFunc([]rune(word), func(r rune) bool { return !playerWordRune(r) }) {
			continue
		}
		g.wordReplacements[foldPlayerWord(word)] = cleanStr(strings.TrimSpace(replacement))
	}
}

func playerWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func foldPlayerWord(word string) string { return strings.ToLower(word) }

// cleanPlayerText applies the active realm's rules to player-authored text.
// Match on displayed words, while retaining colour codes in their original
// order. A colour change inside a replaced word takes effect after it.
func (g *Game) cleanPlayerText(text string) string {
	text = cleanStr(text)
	if len(g.wordReplacements) == 0 {
		return text
	}
	// visible holds the displayed characters; offsets[k] is where
	// visible[k] starts in text.
	visible := make([]rune, 0, len(text))
	offsets := make([]int, 0, len(text)+1)
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == '`' && i+1 < len(text) {
			_, next := utf8.DecodeRuneInString(text[i+1:])
			i += 1 + next
			continue
		}
		visible = append(visible, r)
		offsets = append(offsets, i)
		i += size
	}
	// end returns the byte offset just past visible[k].
	end := func(k int) int {
		_, size := utf8.DecodeRuneInString(text[offsets[k]:])
		return offsets[k] + size
	}
	var out strings.Builder
	from := 0
	for i := 0; i < len(visible); {
		if !playerWordRune(visible[i]) {
			i++
			continue
		}
		start := i
		for i < len(visible) && playerWordRune(visible[i]) {
			i++
		}
		replacement, match := g.wordReplacements[foldPlayerWord(string(visible[start:i]))]
		if match {
			out.WriteString(text[from:offsets[start]])
			out.WriteString(replacement)
			from = end(i - 1)
			// Restore codes embedded in the original word.
			for j := start + 1; j < i; j++ {
				out.WriteString(text[end(j-1):offsets[j]])
			}
		}
	}
	out.WriteString(text[from:])
	return out.String()
}
