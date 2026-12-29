package commands

import (
	"fmt"
	"os"

	"github.com/schollz/progressbar/v3"
)

// newProgressBar draws nothing unless stderr is a terminal, so a redirected run stays clean.
func newProgressBar(total int, label string) *progressbar.ProgressBar {
	info, err := os.Stderr.Stat()
	isTerminal := err == nil && info.Mode()&os.ModeCharDevice != 0

	bar := progressbar.NewOptions(total,
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetVisibility(isTerminal && total > 0),
		// Indented and drawn with the lines the rest of the output uses.
		progressbar.OptionSetDescription(fmt.Sprintf("  %-10s", label)),
		progressbar.OptionSetWidth(20),
		progressbar.OptionSetTheme(progressbar.Theme{Saucer: "━", SaucerPadding: "─"}),
		progressbar.OptionShowCount(),
		progressbar.OptionClearOnFinish())
	_ = bar.RenderBlank()
	return bar
}
