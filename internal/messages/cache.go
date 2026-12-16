package messages

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func DefaultCachePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("user cache dir: %w", err)
	}
	// DSK-R13
	return filepath.Join(dir, "vy-eangel", "messages.json"), nil
}

func LoadCachedLibrary(path string) (Library, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Library{}, fmt.Errorf("read message cache: %w", err)
	}
	// DSK-R07b
	return ParseLibrary(data)
}

func SaveCachedLibrary(path string, library Library) error {
	// DSK-R13
	if err := ValidateLibrary(library); err != nil {
		return err
	}
	data, err := json.MarshalIndent(library, "", "  ")
	if err != nil {
		return fmt.Errorf("encode message cache: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create message cache dir: %w", err)
	}
	// DSK-R13
	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write message cache: %w", err)
	}
	return nil
}

func LoadPreferredLibrary(cachePath string) (Library, error) {
	// DSK-R13
	if cachePath != "" {
		if cached, err := LoadCachedLibrary(cachePath); err == nil {
			return cached, nil
		}
	}
	// DSK-R07b
	return EmbeddedLibrary()
}
