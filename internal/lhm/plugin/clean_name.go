package plugin

import (
	"regexp"
	"strings"
	"unicode"
)

// A name that Libre Hardware Monitor read from a fixed-size field of the
// hardware can carry what is behind its end: the part number of a memory
// module arrives as "7000Series", eleven NUL characters and "A\x00A\x00A\x00}".
// The text ends at the first NUL. What follows up to the next space is
// leftover from the field.
//
// Workaround for LibreHardwareMonitor #2081, fixed upstream after v0.9.6.
// It goes once an LHM release carries the fix (#124).
var afterNUL = regexp.MustCompile(`\x00\S*`)

// cleanName is a name as it is shown: without what follows a NUL, without
// other control characters, and with single spaces.
func cleanName(name string) string {
	name = afterNUL.ReplaceAllString(name, "")
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, name)
	return strings.Join(strings.Fields(name), " ")
}
