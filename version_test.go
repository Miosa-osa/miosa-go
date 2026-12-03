package miosa

import "testing"

func TestReleaseVersion(t *testing.T) {
	if sdkVersion != "2.5.0" { // x-release-please-version
		t.Fatalf("sdkVersion = %q, want 2.5.0", sdkVersion) // x-release-please-version
	}
}
