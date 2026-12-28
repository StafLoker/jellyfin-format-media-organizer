package commands

import (
	"fmt"
	"strings"
)

func printDryRunBanner() {
	border := strings.Repeat("─", width-2)
	fmt.Printf("┌%s┐\n", border)
	for _, line := range []string{"DRY RUN MODE", "No files will be modified"} {
		left := (width - 2 - len(line)) / 2
		fmt.Printf("│%*s%-*s│\n", left, "", width-2-left, line)
	}
	fmt.Printf("└%s┘\n\n", border)
}
