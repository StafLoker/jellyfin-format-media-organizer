package batch

import (
	"fmt"
	"path/filepath"

	"jfmo/internal/utils/files"
)

// link hard links a download into a library. It replaces the file that is there.
type link struct{}

func (link) names() (done, failed string) {
	return "linked", "link failed"
}

// conflict lets the same source claim its name again.
func (link) conflict(from, _, claimedBy string) error {
	var err error

	if claimedBy != "" && claimedBy != from {
		err = fmt.Errorf("%w: %s has it", files.ErrTaken, filepath.Base(claimedBy))
	}
	return err
}

func (link) perform(from, to string) error {
	return files.Link(from, to)
}
