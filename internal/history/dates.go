package history

import "sort"

// UniqueDates returns all unique local dates (YYYY-MM-DD) that have at least
// one substantive message, sorted newest-first.
func UniqueDates(path string) ([]string, error) {
	entries, _, err := Parse(path, 0)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	for _, e := range entries {
		if IsSubstantive(e) {
			seen[e.Time().Local().Format("2006-01-02")] = true
		}
	}

	dates := make([]string, 0, len(seen))
	for d := range seen {
		dates = append(dates, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	return dates, nil
}
