// Package version holds build metadata stamped in by the Makefile via -ldflags.
package version

import "fmt"

var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)

func String() string {
	if Commit == "" {
		return Version
	}
	return fmt.Sprintf("%s (%s, %s)", Version, ShortCommit(), Date)
}

// ShortCommit is the first 7 characters of Commit, or empty when it is unset.
func ShortCommit() string {
	return Commit[:min(len(Commit), 7)]
}
