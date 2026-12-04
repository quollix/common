package utils

import "strings"

const (
	latestTagPrefix = "latest-"
	stableTagPrefix = "stable-"
)

// SplitTag separates the prefix, version, and suffix in a Docker image tag.
func SplitTag(tag string) (string, string, string) {
	prefix := ""
	if strings.HasPrefix(tag, "v") {
		prefix = "v"
		tag = strings.TrimPrefix(tag, prefix)
	} else if strings.HasPrefix(tag, latestTagPrefix) {
		prefix = latestTagPrefix
		tag = strings.TrimPrefix(tag, prefix)
	} else if strings.HasPrefix(tag, stableTagPrefix) {
		prefix = stableTagPrefix
		tag = strings.TrimPrefix(tag, prefix)
	}
	suffix := ""
	if index := strings.Index(tag, "-"); index != -1 {
		suffix = tag[index:]
		tag = tag[:index]
	}
	return prefix, tag, suffix
}
