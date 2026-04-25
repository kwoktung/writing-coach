package history

import (
	"bufio"
	"encoding/json"
	"os"
	"time"
)

type Entry struct {
	Display   string `json:"display"`
	Timestamp int64  `json:"timestamp"`
	Project   string `json:"project"`
}

func (e Entry) Time() time.Time {
	return time.UnixMilli(e.Timestamp)
}

// Parse reads history.jsonl starting at startLine (0-indexed) and returns
// all parsed entries along with the total number of lines read.
func Parse(path string, startLine int) ([]Entry, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()

	var entries []Entry
	lineNum := 0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		if lineNum < startLine {
			lineNum++
			continue
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			lineNum++
			continue
		}
		var e Entry
		if err := json.Unmarshal(line, &e); err == nil && e.Display != "" {
			entries = append(entries, e)
		}
		lineNum++
	}
	return entries, lineNum, scanner.Err()
}
