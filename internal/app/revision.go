package app

import "runtime/debug"

// revision is the git revision of the build. The Dockerfile sets it with
// -ldflags "-X github.com/alvaroofernaandez/familista/internal/app.revision=<sha>";
// without it the VCS stamp of `go build` is used.
var revision string

// Revision reports the git revision the binary was built from, or "unknown".
func Revision() string {
	if revision != "" && revision != "unknown" {
		return revision
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && s.Value != "" {
				return s.Value
			}
		}
	}
	return "unknown"
}
