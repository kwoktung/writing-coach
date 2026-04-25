package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"kwoktung.com/writing-coach/internal/state"
	"kwoktung.com/writing-coach/internal/tui"
)

var viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Browse and view existing correction files",
	RunE:  runView,
}

func runView(_ *cobra.Command, _ []string) error {
	correctionDir := filepath.Join(state.BaseDir(), "correction")

	entries, err := os.ReadDir(correctionDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No correction files found. Run `coach correct generate` first.")
			return nil
		}
		return err
	}

	var dates []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			dates = append(dates, strings.TrimSuffix(e.Name(), ".md"))
		}
	}

	if len(dates) == 0 {
		fmt.Println("No correction files found. Run `coach correct generate` first.")
		return nil
	}

	// newest first
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))

	items := make([]tui.DateItem, len(dates))
	for i, d := range dates {
		items[i] = tui.DateItem{Date: d, Corrected: true}
	}

	date, err := tui.RunDatePicker(items)
	if err != nil {
		return err
	}
	if date == "" {
		fmt.Println("Cancelled.")
		return nil
	}

	content, err := os.ReadFile(filepath.Join(correctionDir, date+".md"))
	if err != nil {
		return err
	}

	return tui.RunViewer(fmt.Sprintf("Corrections — %s", date), string(content))
}
