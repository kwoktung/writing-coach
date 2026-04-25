package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"kwoktung.com/writing-coach/internal/claude"
	"kwoktung.com/writing-coach/internal/state"
)

var days int

var summarizeCmd = &cobra.Command{
	Use:   "summarize",
	Short: "Generate a pattern summary from recent correction logs",
	RunE:  runSummarize,
}

func init() {
	summarizeCmd.Flags().IntVar(&days, "days", 7, "Number of past days to include")
}

func runSummarize(_ *cobra.Command, _ []string) error {
	baseDir := state.BaseDir()
	if err := claude.EnsureBaseDir(baseDir); err != nil {
		return fmt.Errorf("setup dirs: %w", err)
	}

	correctionDir := filepath.Join(baseDir, "correction")
	now := time.Now()

	var parts []string
	for i := 0; i < days; i++ {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		p := filepath.Join(correctionDir, date+".md")
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		parts = append(parts, string(data))
	}

	if len(parts) == 0 {
		fmt.Printf("No correction files found for the past %d days.\n", days)
		return nil
	}

	fmt.Printf("Summarizing %d day(s) of corrections...\n", len(parts))
	combined := strings.Join(parts, "\n\n---\n\n")

	result, err := claude.WeeklySummary(combined)
	if err != nil {
		return fmt.Errorf("summary: %w", err)
	}

	summaryDir := filepath.Join(baseDir, "summary")
	if err := os.MkdirAll(summaryDir, 0755); err != nil {
		return err
	}
	dateStr := now.Format("2006-01-02")
	outPath := filepath.Join(summaryDir, dateStr+".md")

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Writing Summary — %s\n\n", dateStr))

	if len(result.Patterns) > 0 {
		sb.WriteString("## 🔁 Recurring Patterns\n\n")
		for i, p := range result.Patterns {
			sb.WriteString(fmt.Sprintf("%d. **%s**\n   > Example: %s\n\n", i+1, p.Pattern, p.Example))
		}
	}

	sb.WriteString("## ⭐ Best Transformation\n\n")
	sb.WriteString(fmt.Sprintf("**Original:** %s\n\n", result.BestTransformation.Original))
	sb.WriteString(fmt.Sprintf("**Polished:** %s\n\n", result.BestTransformation.Polished))

	if len(result.VocabularyToPractice) > 0 {
		sb.WriteString("## 📚 Vocabulary to Practice\n\n")
		for _, v := range result.VocabularyToPractice {
			sb.WriteString(fmt.Sprintf("- %s\n", v))
		}
		sb.WriteString("\n")
	}

	if err := os.WriteFile(outPath, []byte(sb.String()), 0644); err != nil {
		return err
	}
	fmt.Printf("Written to %s\n", outPath)
	return nil
}
