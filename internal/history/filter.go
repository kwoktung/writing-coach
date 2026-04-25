package history

import (
	"regexp"
	"strings"
	"unicode"
)

var pastedRe = regexp.MustCompile(`^\[Pasted text`)

// IsSubstantive returns true if the entry is worth evaluating for writing quality.
func IsSubstantive(e Entry) bool {
	d := strings.TrimSpace(e.Display)
	if d == "" {
		return false
	}
	if strings.HasPrefix(d, "/") {
		return false
	}
	if strings.HasPrefix(d, "@") {
		return false
	}
	if pastedRe.MatchString(d) {
		return false
	}
	words := strings.Fields(d)
	if len(words) < 5 {
		return false
	}
	// must contain at least one lowercase letter sequence
	for _, r := range d {
		if unicode.IsLower(r) {
			return true
		}
	}
	return false
}
