package cmd

import "github.com/spf13/cobra"

var correctCmd = &cobra.Command{
	Use:   "correct",
	Short: "Generate or view per-message writing corrections",
}

func init() {
	correctCmd.AddCommand(generateCmd)
	correctCmd.AddCommand(viewCmd)
}
