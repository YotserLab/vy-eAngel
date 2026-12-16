package messages

import (
	"os"
	"path/filepath"
	"testing"
)

func Test_DSK_R13ValidatedLibraryIsCachedAndPreferredOnLaterStartup(t *testing.T) {
	dir := t.TempDir()
	cachePath := filepath.Join(dir, "vy-eangel", "messages.json")
	library, err := ParseLibrary([]byte(syncValidJSON()))
	if err != nil {
		t.Fatalf("ParseLibrary error = %v", err)
	}
	if err := SaveCachedLibrary(cachePath, library); err != nil {
		t.Fatalf("SaveCachedLibrary error = %v", err)
	}
	if _, err := os.Stat(cachePath); err != nil {
		t.Fatalf("cache file stat error = %v", err)
	}

	preferred, err := LoadPreferredLibrary(cachePath)
	if err != nil {
		t.Fatalf("LoadPreferredLibrary error = %v", err)
	}
	if len(preferred.Messages) != 1 || preferred.Messages[0].ID != "downloaded" {
		t.Fatalf("preferred library = %#v, want cached download", preferred)
	}
}

func Test_DSK_R07bCorruptCacheFallsBackToEmbeddedLibrary(t *testing.T) {
	dir := t.TempDir()
	cachePath := filepath.Join(dir, "vy-eangel", "messages.json")
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath, []byte(`{"version":1,"messages":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	preferred, err := LoadPreferredLibrary(cachePath)
	if err != nil {
		t.Fatalf("LoadPreferredLibrary error = %v", err)
	}
	if len(preferred.Messages) < 8 {
		t.Fatalf("preferred library has %d messages, want embedded fallback", len(preferred.Messages))
	}
}
