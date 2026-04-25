package history

import (
	"regexp"
	"strings"
	"unicode"
)

var pastedRe = regexp.MustCompile(`^\[Pasted text`)

func messageKey(display string) string {
	words := strings.Fields(strings.ToLower(display))
	if len(words) > 10 {
		words = words[:10]
	}
	return strings.Join(words, " ")
}

// Deduplicate removes earlier drafts of messages that share the same first-10-word
// key, keeping only the latest version of each. Order is preserved.
func Deduplicate(entries []Entry) []Entry {
	latest := make(map[string]int64)
	for _, e := range entries {
		key := messageKey(e.Display)
		if e.Timestamp > latest[key] {
			latest[key] = e.Timestamp
		}
	}
	seen := make(map[string]bool)
	result := make([]Entry, 0, len(entries))
	for _, e := range entries {
		key := messageKey(e.Display)
		if !seen[key] && e.Timestamp == latest[key] {
			result = append(result, e)
			seen[key] = true
		}
	}
	return result
}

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
