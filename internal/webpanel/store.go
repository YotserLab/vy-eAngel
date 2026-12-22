package webpanel

import (
	"encoding/json"
	"os"

	"github.com/yotserlab/vy-eangel/internal/config"
)

// FileConfigStore adapts the JSON config file to the server's read/write
// hooks, validating every write through the standard loader so a bad
// patch never persists a corrupt file (WEB-R03/04/05).
type FileConfigStore struct {
	Path string
}

func (f FileConfigStore) Read() (map[string]any, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return map[string]any{}, nil
	}
	out := map[string]any{}
	if err := json.Unmarshal(data, &out); err != nil {
		return map[string]any{}, nil
	}
	return out, nil
}

func (f FileConfigStore) Write(mutate func(map[string]any) error) error {
	current, err := f.Read()
	if err != nil {
		return err
	}
	if err := mutate(current); err != nil {
		return err
	}
	data, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return err
	}
	tmp := f.Path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	// validate the merged result through the real loader before committing
	if cfg := config.Load(tmp); !config.Valid(cfg) {
		_ = os.Remove(tmp)
		return &ValidationError{Msg: "invalid configuration values"}
	}
	return os.Rename(tmp, f.Path)
}
