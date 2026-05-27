package doublestar

import (
	"io/fs"
)

// Returns true if the pattern could "unintentionally" match hidden files/dirs.
// An unintentional pattern would use a meta character that could match
// anything.
func couldUnintentionallyMatchHidden(pattern string) bool { _ = "STUB: not implemented"; return false }

// skip next byte

// Returns true if the file is "hidden"
func isHiddenPath(_filename string, info fs.DirEntry) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}
