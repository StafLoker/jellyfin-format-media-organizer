package batch

import (
	"fmt"
	"os"
	"path/filepath"

	"jfmo/internal/utils/files"
)

// rename moves a file of a library. It never overwrites another.
type rename struct{}

func (rename) names() (done, failed string) {
	return "renamed", "rename failed"
}

func (rename) conflict(from, to, claimedBy string) error {
	source, err := os.Stat(from)
	target, targetErr := os.Stat(to)
	// On a case-insensitive disk a change of case finds itself at the new name.
	if err == nil && (claimedBy != "" || targetErr == nil && !os.SameFile(source, target)) {
		err = fmt.Errorf("%w: %s", files.ErrTaken, to)
	}
	return err
}

func (rename) perform(from, to string) error {
	err := os.MkdirAll(filepath.Dir(to), 0o777)
	if err == nil {
		err = os.Rename(from, to)
	}
	return err
}
