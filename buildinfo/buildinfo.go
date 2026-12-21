// Package buildinfo holds the build metadata of a command line tool.
package buildinfo

import "strings"

// Version and Commit are set with -ldflags "-X" at build time.
var (
	Version = "dev"
	Commit  = "none"
)

// EnvPrefix is the prefix of the environment variables of a command,
// e.g. "DB_ANON_" for "db-anon".
func EnvPrefix(name string) string {
	valid := func(r rune) rune {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}
	return strings.Map(valid, strings.ToUpper(name)) + "_"
}
