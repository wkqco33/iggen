package buildinfo

import (
	"regexp"
	"testing"
)

// The release workflow compares the tag, this constant and CHANGELOG.md.
func TestVersionLooksLikeSemver(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("Version = %q, want X.Y.Z", Version)
	}
}
