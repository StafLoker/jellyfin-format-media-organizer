package identify

import (
	"log/slog"

	"jfmo/internal/models"
	"jfmo/internal/utils/files"
	"jfmo/internal/utils/video"
)

// videoFile is a video on disk, read for what it says itself.
type videoFile string

func (f videoFile) finding() models.Finding {
	finding := models.Finding{Source: models.FromVideoFile}

	// A show folder has nothing to read.
	if files.IsVideo(string(f)) {
		properties, err := video.Read(string(f))
		if err != nil {
			slog.Debug("not probed", "path", string(f), "error", err)
		}
		finding.Info = models.VideoInfo{Quality: properties.Quality, Codec: properties.Codec, HDR: properties.HDR}
	}
	return finding
}
