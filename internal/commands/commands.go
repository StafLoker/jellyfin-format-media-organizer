// Package commands runs "import" and "rename" and prints what they did.
package commands

import (
	"errors"
	"fmt"
	"strings"
)

// How wide the banner and the line over the totals are.
const width = 51

var errFailed = errors.New("some videos failed")

func printDryRunBanner() {
	border := strings.Repeat("─", width-2)
	fmt.Printf("┌%s┐\n", border)
	for _, line := range []string{"DRY RUN MODE", "No files will be modified"} {
		left := (width - 2 - len(line)) / 2
		fmt.Printf("│%*s%-*s│\n", left, "", width-2-left, line)
	}
	fmt.Printf("└%s┘\n\n", border)
}

// printTotals ends the output of a command: the totals under a line, and the banner of a dry run
// again, as the first one may have scrolled away.
func printTotals(totals string, dryRun bool) {
	fmt.Printf("  %s\n  %s\n\n", strings.Repeat("─", width), totals)
	if dryRun {
		printDryRunBanner()
	}
}
