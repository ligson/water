package version

import (
	_ "embed"
	"strings"
)

// Current is replaced by the release build with the tagged version.
var Current = "dev"

// Changelog contains the release notes embedded into the single binary.
//
//go:embed changelog.md
var Changelog string

type Release struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Changes []string `json:"changes"`
}

func Releases() []Release {
	lines := strings.Split(strings.ReplaceAll(Changelog, "\r\n", "\n"), "\n")
	items := make([]Release, 0)
	var current *Release
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## [") {
			if current != nil && len(current.Changes) > 0 {
				items = append(items, *current)
			}
			end := strings.Index(line, "]")
			if end < 0 {
				current = nil
				continue
			}
			versionName := strings.TrimSpace(strings.TrimPrefix(line[4:end], "["))
			date := ""
			if separator := strings.Index(line[end+1:], "-"); separator >= 0 {
				date = strings.TrimSpace(line[end+1+separator+1:])
			}
			current = &Release{Version: versionName, Date: date, Changes: make([]string, 0)}
			continue
		}
		if current == nil || !strings.HasPrefix(line, "-") {
			continue
		}
		change := strings.TrimSpace(strings.TrimPrefix(line, "-"))
		if change != "" {
			current.Changes = append(current.Changes, change)
		}
	}
	if current != nil && len(current.Changes) > 0 {
		items = append(items, *current)
	}
	return items
}
