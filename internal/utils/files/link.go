package files

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrTaken = errors.New("the new name is taken")

// Link hard links source at dest. Another file at dest is replaced only once the new link exists.
func Link(source, dest string) error {
	var temp string

	from, err := os.Stat(source)
	if err != nil {
		return err
	}
	if to, err := os.Stat(dest); err == nil && os.SameFile(from, to) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o777); err != nil {
		return err
	}
	// A directory of its own, so concurrent links never share a temporary name.
	if temp, err = os.MkdirTemp(filepath.Dir(dest), ".jfmo-*"); err != nil {
		return err
	}
	// Linked aside first and then renamed over dest, which is atomic.
	staged := filepath.Join(temp, "link")
	err = os.Link(source, staged)
	if err == nil {
		err = os.Rename(staged, dest)
	}
	return errors.Join(err, os.RemoveAll(temp))
}
