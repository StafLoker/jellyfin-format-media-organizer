// Package parser reads what a video is from its release name.
package parser

import (
	"jfmo/internal/models"
	"jfmo/internal/parser/steps"
	"jfmo/internal/utils/regex"
)

// oml-ignore: global-state -- read-only
var seasonFolder = regex.Compile(`(?i)^(?:season|сезон)[ ._]*([0-9]{1,2})$`)

// ParseName reads the name of a file or folder. season is the one its folder states, if any.
// The order of the steps matters: each one reads what the previous ones left.
func ParseName(path, season string) models.VideoInfo {
	name := steps.NewReleaseName(path, season)

	name.ReadExtension()
	name.ReadSeason()
	name.ReadEpisode()
	name.ReadYear()
	name.ReadSource()
	name.ReadCodec()
	name.ReadHDR()
	name.ReadService()
	name.ReadReleaseGroup()
	name.ReadQuality()
	name.DetectMediaType()
	name.ReadTitle()
	return name.Info
}

// SeasonFromFolder returns the season a folder stands for. A folder that also names an episode
// holds one release, not a season.
func SeasonFromFolder(name string) string {
	var season string

	if m := regex.Find(seasonFolder, name); m != nil {
		season = steps.PadNumber(m.GroupByNumber(1).String())
	} else if info := ParseName(name, ""); info.Episode == "" {
		season = info.Season
	}
	return season
}
