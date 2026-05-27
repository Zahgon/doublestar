package doublestar

// Validate a pattern. Patterns are validated while they run in Match(),
// PathMatch(), and Glob(), so, you normally wouldn't need to call this.
// However, there are cases where this might be useful: for example, if your
// program allows a user to enter a pattern that you'll run at a later time,
// you might want to validate it.
//
// ValidatePattern assumes your pattern uses '/' as the path separator.
func ValidatePattern(s string) bool { _ = "STUB: not implemented"; return false }

// Like ValidatePattern, only uses your OS path separator. In other words, use
// ValidatePattern if you would normally use Match() or Glob(). Use
// ValidatePathPattern if you would normally use PathMatch(). Keep in mind,
// Glob() requires '/' separators, even if your OS uses something else.
func ValidatePathPattern(s string) bool { _ = "STUB: not implemented"; return false }

func doValidatePattern(s string, separator rune) bool { _ = "STUB: not implemented"; return false }

// skip the next byte - return false if there is no next byte

// class didn't end

// class didn't end or empty character class

// looks good

// class didn't end

// alt end without a corresponding start

// valid as long as all alts are closed
