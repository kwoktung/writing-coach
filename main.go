package main

import (
	"fmt"
	"os"

	"kwoktung.com/writing-coach/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
