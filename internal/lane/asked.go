package lane

import (
	"strings"
	"unicode"
)

// Asked finds lines like "Lane: careful, because it deletes old games" in commit messages.
// Each one is only one more reason, and the strictest reason wins. So you can ask for
// more testing, but never for less.
func Asked(messages string) []Reason {
	var reasons []Reason
	for line := range strings.Lines(messages) {
		line = strings.TrimSpace(line)
		name, rest, _ := strings.Cut(line, ":")
		if !strings.EqualFold(name, "lane") {
			continue
		}
		words := strings.FieldsFunc(strings.ToLower(rest), func(r rune) bool {
			return !unicode.IsLetter(r) && r != '-' // so "careful," is "careful"
		})
		asked := Careful // for a typo like "carefull", the safe answer
		for l := NoShip; l <= Careful; l++ {
			if len(words) > 0 && words[0] == l.String() {
				asked = l
			}
		}
		reasons = append(reasons, Reason{Lane: asked, Why: line})
	}
	return reasons
}
