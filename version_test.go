package miosa

import "testing"

func TestReleaseVersion(t *testing.T) {
	if sdkVersion != "2.7.0" { // x-release-please-version
		t.Fatalf("sdkVersion = %q, want 2.7.0", sdkVersion) // x-release-please-version
	}
}
