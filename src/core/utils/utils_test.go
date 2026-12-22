package utils

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies that credential-related names are identified while ordinary settings are not.
func TestIsSensitiveEnvironmentVariable(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "BOT_TOKEN", want: true},
		{name: "WEBHOOK_URL", want: true},
		{name: "DATABASE_URL", want: true},
		{name: "BOT_STATUS", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isSensitiveEnvironmentVariable(test.name); got != test.want {
				t.Errorf("isSensitiveEnvironmentVariable(%q) = %t, want %t", test.name, got, test.want)
			}
		})
	}
}

// Covers configured, missing, and empty avatar paths and their reported status markers.
func TestEnvironmentVariableStatusChecksAvatarFile(t *testing.T) {
	avatarPath := filepath.Join(t.TempDir(), "avatar.png")
	if err := os.WriteFile(avatarPath, []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		value      string
		wantMarker string
		wantStatus string
	}{
		{name: "existing avatar", value: avatarPath, wantMarker: "[✓]", wantStatus: "file exists"},
		{name: "missing avatar", value: filepath.Join(t.TempDir(), "missing.png"), wantMarker: "[!]", wantStatus: "path does not exist or is not a file"},
		{name: "empty avatar", wantMarker: "[!]", wantStatus: "path is not configured"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotMarker, gotStatus := environmentVariableStatus("SERVER_IMG_FILE_NAME", test.value)
			if gotMarker != test.wantMarker || gotStatus != test.wantStatus {
				t.Errorf("environmentVariableStatus() = (%q, %q), want (%q, %q)", gotMarker, gotStatus, test.wantMarker, test.wantStatus)
			}
		})
	}
}
