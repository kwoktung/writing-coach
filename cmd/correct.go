package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"kwoktung.com/writing-coach/internal/claude"
	"kwoktung.com/writing-coach/internal/history"
	"kwoktung.com/writing-coach/internal/state"
)

var targetDate string

var correctCmd = &cobra.Command{
	Use:   "correct",
	Short: "Generate per-message writing feedback for today's and yesterday's messages",
	RunE:  runCorrect,
}

func init() {
	correctCmd.Flags().StringVar(&targetDate, "date", "", "Process messages from a specific date (YYYY-MM-DD); skips cursor update")
}

func runCorrect(_ *cobra.Command, _ []string) error {
	baseDir := state.BaseDir()
	if err := claude.EnsureBaseDir(baseDir); err != nil {
		return fmt.Errorf("setup dirs: %w", err)
	}

	st, err := state.Load()
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}

	home, _ := os.UserHomeDir()
	historyPath := filepath.Join(home, ".claude", "history.jsonl")

	entries, totalLines, err := history.Parse(historyPath, st.LastLine)
	if err != nil {
		return fmt.Errorf("parse history: %w", err)
	}

	now := time.Now()
	var allowedDates []string
	if targetDate != "" {
		if _, err := time.ParseInLocation("2006-01-02", targetDate, time.Local); err != nil {
			return fmt.Errorf("invalid --date format (want YYYY-MM-DD): %w", err)
		}
		allowedDates = []string{targetDate}
	} else {
		allowedDates = []string{
			now.Local().Format("2006-01-02"),
			now.Local().AddDate(0, 0, -1).Format("2006-01-02"),
		}
	}

	allowed := make(map[string]bool, len(allowedDates))
	for _, d := range allowedDates {
		allowed[d] = true
	}

	var msgs []history.Entry
	for _, e := range entries {
		dateKey := e.Time().Local().Format("2006-01-02")
		if allowed[dateKey] && history.IsSubstantive(e) {
			msgs = append(msgs, e)
		}
	}

	if len(msgs) == 0 {
		fmt.Println("No new messages to review.")
		if targetDate == "" {
			return state.Save(state.State{LastLine: totalLines})
		}
		return nil
	}

	fmt.Printf("Processing %d messages...\n", len(msgs))

	// Collect compact results first to find the most flawed message
	type msgResult struct {
		entry   history.Entry
		compact *claude.CompactResult
	}
	results := make([]msgResult, len(msgs))
	mostFlawedIdx := 0

	for i, msg := range msgs {
		fmt.Printf("  [%d/%d] %s\n", i+1, len(msgs), truncate(msg.Display, 60))
		res, err := claude.CompactFeedback(msg.Display)
		if err != nil {
			return fmt.Errorf("feedback for message %d: %w", i+1, err)
		}
		results[i] = msgResult{entry: msg, compact: res}
		if len(res.Corrections) > len(results[mostFlawedIdx].compact.Corrections) {
			mostFlawedIdx = i
		}
	}

	// Get full feedback for the most flawed message
	var fullResult *claude.FullResult
	if len(results[mostFlawedIdx].compact.Corrections) > 0 {
		fmt.Printf("  Getting full feedback for featured message...\n")
		fullResult, err = claude.FullFeedback(results[mostFlawedIdx].entry.Display)
		if err != nil {
			return fmt.Errorf("full feedback: %w", err)
		}
	}

	// Write output
	correctionDir := filepath.Join(baseDir, "correction")
	if err := os.MkdirAll(correctionDir, 0755); err != nil {
		return err
	}
	dateStr := now.Format("2006-01-02")
	outPath := filepath.Join(correctionDir, dateStr+".md")

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Writing Corrections — %s\n\n", dateStr))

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

	flag := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	f, err := os.OpenFile(outPath, flag, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(sb.String())
	if err != nil {
		return err
	}

	fmt.Printf("Written to %s\n", outPath)
	if targetDate != "" {
		return nil
	}
	return state.Save(state.State{LastLine: totalLines})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
