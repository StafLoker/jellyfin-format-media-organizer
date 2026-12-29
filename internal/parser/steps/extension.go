package steps

import (
	"path/filepath"

	"jfmo/internal/utils/files"
)

func (r *ReleaseName) ReadExtension() {
	if files.IsVideo(r.unread) && filepath.Ext(r.unread) != r.unread {
		r.Info.Extension = filepath.Ext(r.unread)
		r.unread = files.TrimExtension(r.unread)
	}
}
