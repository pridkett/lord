package game

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/encoding/charmap"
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
			slices.ContainsFunc([]byte(word), func(b byte) bool { return !playerWordByte(b) }) {
			continue
		}
		g.wordReplacements[foldPlayerWord(word)] = cleanStr(strings.TrimSpace(replacement))
	}
}

func playerWordByte(b byte) bool {
	r := charmap.CodePage437.DecodeByte(b)
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func foldPlayerWord(word string) string {
	var folded strings.Builder
	for i := 0; i < len(word); i++ {
		folded.WriteRune(unicode.ToLower(charmap.CodePage437.DecodeByte(word[i])))
	}
	return folded.String()
}

// cleanPlayerText applies the active realm's rules to player-authored text.
// Match on displayed words, while retaining colour codes in their original
// order. A colour change inside a replaced word takes effect after it.
func (g *Game) cleanPlayerText(text string) string {
	text = cleanStr(text)
	if len(g.wordReplacements) == 0 {
		return text
	}
	visible := make([]byte, 0, len(text))
	offsets := make([]int, 0, len(text))
	for i := 0; i < len(text); i++ {
		if text[i] == '`' && i+1 < len(text) {
			i++
			continue
		}
		visible = append(visible, text[i])
		offsets = append(offsets, i)
	}
	var out strings.Builder
	from := 0
	for i := 0; i < len(visible); {
		if !playerWordByte(visible[i]) {
			i++
			continue
		}
		start := i
		for i < len(visible) && playerWordByte(visible[i]) {
			i++
		}
		replacement, match := g.wordReplacements[foldPlayerWord(string(visible[start:i]))]
		if match {
			out.WriteString(text[from:offsets[start]])
			out.WriteString(replacement)
			from = offsets[i-1] + 1
			// Restore codes embedded in the original word.
			for j := start + 1; j < i; j++ {
				out.WriteString(text[offsets[j-1]+1 : offsets[j]])
			}
		}
	}
	out.WriteString(text[from:])
	return out.String()
}
