package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"
	"kwoktung.com/writing-coach/internal/claude"
	"kwoktung.com/writing-coach/internal/history"
	"kwoktung.com/writing-coach/internal/state"
	"kwoktung.com/writing-coach/internal/tui"
)

var targetDate string

var correctCmd = &cobra.Command{
	Use:   "correct",
	Short: "Generate per-message writing feedback for a selected date",
	RunE:  runCorrect,
}

func init() {
	correctCmd.Flags().StringVar(&targetDate, "date", "", "Date to process (YYYY-MM-DD); skips interactive picker")
}

func runCorrect(_ *cobra.Command, _ []string) error {
	baseDir := state.BaseDir()
	if err := claude.EnsureBaseDir(baseDir); err != nil {
		return fmt.Errorf("setup dirs: %w", err)
	}

	home, _ := os.UserHomeDir()
	historyPath := filepath.Join(home, ".claude", "history.jsonl")
	correctionDir := filepath.Join(baseDir, "correction")

	date := targetDate
	if date == "" {
		dates, err := history.UniqueDates(historyPath)
		if err != nil {
			return fmt.Errorf("scan history: %w", err)
		}

		items := make([]tui.DateItem, len(dates))
		for i, d := range dates {
			_, statErr := os.Stat(filepath.Join(correctionDir, d+".md"))
			items[i] = tui.DateItem{Date: d, Corrected: statErr == nil}
		}

		date, err = tui.RunDatePicker(items)
		if err != nil {
			return err
		}
		if date == "" {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	if _, err := time.ParseInLocation("2006-01-02", date, time.Local); err != nil {
		return fmt.Errorf("invalid --date format (want YYYY-MM-DD): %w", err)
	}

	entries, _, err := history.Parse(historyPath, 0)
	if err != nil {
		return fmt.Errorf("parse history: %w", err)
	}

	var msgs []history.Entry
	for _, e := range entries {
		if e.Time().Local().Format("2006-01-02") == date && history.IsSubstantive(e) {
			msgs = append(msgs, e)
		}
	}

	msgs = history.Deduplicate(msgs)

	if len(msgs) == 0 {
		fmt.Printf("No substantive messages found for %s.\n", date)
		return nil
	}

	fmt.Printf("Processing %d messages for %s (parallel, window=10)...\n", len(msgs), date)

	type msgResult struct {
		entry   history.Entry
		compact *claude.CompactResult
		err     error
	}
	results := make([]msgResult, len(msgs))

	const workerWindow = 10
	sem := make(chan struct{}, workerWindow)
	var wg sync.WaitGroup
	var done atomic.Int32

	for i, msg := range msgs {
		wg.Add(1)
		go func(i int, msg history.Entry) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			res, ferr := claude.CompactFeedback(msg.Display)
			results[i] = msgResult{entry: msg, compact: res, err: ferr}
			n := done.Add(1)
			fmt.Printf("  [%d/%d] %s\n", n, len(msgs), truncate(msg.Display, 60))
		}(i, msg)
	}
	wg.Wait()

	for i, r := range results {
		if r.err != nil {
			return fmt.Errorf("feedback for message %d: %w", i+1, r.err)
		}
	}

	mostFlawedIdx := 0
	for i, r := range results {
		if len(r.compact.Corrections) > len(results[mostFlawedIdx].compact.Corrections) {
			mostFlawedIdx = i
		}
	}

	var fullResult *claude.FullResult
	if len(results[mostFlawedIdx].compact.Corrections) > 0 {
		fmt.Printf("  Getting full feedback for featured message...\n")
		fullResult, err = claude.FullFeedback(results[mostFlawedIdx].entry.Display)
		if err != nil {
			return fmt.Errorf("full feedback: %w", err)
		}
	}

	if err := os.MkdirAll(correctionDir, 0755); err != nil {
		return err
	}
	outPath := filepath.Join(correctionDir, date+".md")

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Writing Corrections — %s\n\n", date))

	for i, r := range results {
		t := r.entry.Time().Local().Format("15:04")
		sb.WriteString("---\n\n")

		if i == mostFlawedIdx && fullResult != nil {
			sb.WriteString(fmt.Sprintf("### ⭐ [%s] Featured Message\n\n", t))
			sb.WriteString(fmt.Sprintf("> %s\n\n", r.entry.Display))
			sb.WriteString(fmt.Sprintf("### 1. ✨ Polished Version\n%s\n\n", fullResult.Polished))
			if fullResult.Alternative != "" {
				sb.WriteString(fmt.Sprintf("### 2. 🔄 Alternative Version\n%s _%s_\n\n", fullResult.Alternative, fullResult.AlternativeStyle))
			}
			if len(fullResult.Corrections) > 0 {
				sb.WriteString("### 3. 🔍 Key Corrections\n")
				for _, c := range fullResult.Corrections {
					sb.WriteString(fmt.Sprintf("- ❌ \"%s\" → ✅ \"%s\" — %s\n", c.Original, c.Corrected, c.Reason))
				}
				sb.WriteString("\n")
			}
			if len(fullResult.VocabularyUpgrades) > 0 {
				sb.WriteString("### 4. 📚 Vocabulary Upgrade\n")
				for _, v := range fullResult.VocabularyUpgrades {
					sb.WriteString(fmt.Sprintf("- **%s** → **%s**: %s\n", v.Basic, v.Upgrade, v.Example))
				}
				sb.WriteString("\n")
			}
			if fullResult.OneTip != "" {
				sb.WriteString(fmt.Sprintf("### 5. 🎯 One Tip\n%s\n\n", fullResult.OneTip))
			}
		} else {
			sb.WriteString(fmt.Sprintf("### [%s] `%s`\n\n", t, truncate(r.entry.Display, 80)))
			if r.compact.WellWritten && len(r.compact.Corrections) == 0 {
				sb.WriteString(fmt.Sprintf("**Polished:** %s\n\n✅ Well written.\n\n", r.compact.Polished))
			} else {
				sb.WriteString(fmt.Sprintf("**Polished:** %s\n\n", r.compact.Polished))
				if len(r.compact.Corrections) > 0 {
					sb.WriteString("**Corrections:**\n")
					for _, c := range r.compact.Corrections {
						sb.WriteString(fmt.Sprintf("- ❌ \"%s\" → ✅ \"%s\" — %s\n", c.Original, c.Corrected, c.Reason))
					}
					sb.WriteString("\n")
				}
			}
		}
	}

	if err := os.WriteFile(outPath, []byte(sb.String()), 0644); err != nil {
		return err
	}
	fmt.Printf("Written to %s\n", outPath)
	return nil
}

func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
