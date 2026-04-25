package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "coach",
	Short: "Writing coach — get feedback on your English from Claude Code chat history",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(correctCmd)
	rootCmd.AddCommand(summarizeCmd)
}
