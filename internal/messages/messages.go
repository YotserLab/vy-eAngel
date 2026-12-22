package messages

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

type Message struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Reference string `json:"reference"`
	Theme     string `json:"theme,omitempty"`
}

type Library struct {
	Version  int       `json:"version"`
	Messages []Message `json:"messages"`
}

//go:embed messages.json
var embeddedJSON []byte

func ParseLibrary(data []byte) (Library, error) {
	var library Library
	if err := json.Unmarshal(data, &library); err != nil {
		return Library{}, fmt.Errorf("parse message library: %w", err)
	}
	// DSK-R07a
	if err := ValidateLibrary(library); err != nil {
		return Library{}, err
	}
	return library, nil
}

func ValidateLibrary(library Library) error {
	// DSK-R07
	// DSK-R07a
	if library.Version != 1 {
		return fmt.Errorf("message library version = %d, want 1", library.Version)
	}
	// DSK-R07a
	if len(library.Messages) == 0 {
		return fmt.Errorf("message library must contain at least one message")
	}
	seen := make(map[string]bool, len(library.Messages))
	for i, message := range library.Messages {
		id := strings.TrimSpace(message.ID)
		text := strings.TrimSpace(message.Text)
		reference := strings.TrimSpace(message.Reference)
		// DSK-R07a
		if id == "" || len(id) > 64 || text == "" || len(text) > 500 || reference == "" || len(reference) > 40 {
			return fmt.Errorf("message %d violates id, text or reference constraints", i)
		}
		// DSK-R07a
		if seen[id] {
			return fmt.Errorf("message id %q is duplicated", id)
		}
		seen[id] = true
		// ALT-R01
		if message.Theme != "" && !CanonicalTheme(message.Theme) {
			return fmt.Errorf("message %d has unknown theme %q", i, message.Theme)
		}
	}
	return nil
}

type LibrarySet struct {
	mu     sync.RWMutex
	active Library
	custom []Message
}

func NewLibrarySet(initial Library) *LibrarySet {
	return &LibrarySet{active: initial}
}

func (s *LibrarySet) Active() Library {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// DSK-R12f: custom messages merge with the active library.
	if len(s.custom) == 0 {
		return s.active
	}
	merged := s.active
	merged.Messages = append(append([]Message{}, s.active.Messages...), s.custom...)
	return merged
}

// SetCustom validates and installs user-provided custom messages; invalid
// content returns an error and keeps the previous custom set (DSK-R12f).
func (s *LibrarySet) SetCustom(data []byte) error {
	candidate, err := ParseLibrary(data)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.custom = candidate.Messages
	s.mu.Unlock()
	return nil
}

// CustomCount exposes how many custom messages are installed.
func (s *LibrarySet) CustomCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.custom)
}

func (s *LibrarySet) Replace(data []byte) error {
	candidate, err := ParseLibrary(data)
	// DSK-R07b
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.active = candidate
	s.mu.Unlock()
	return nil
}

func EmbeddedLibrary() (Library, error) {
	// DSK-R07c
	return ParseLibrary(embeddedJSON)
}

func CanonicalTheme(theme string) bool {
	// ALT-R01
	switch theme {
	case "vigilance", "repentance", "hope", "preparation", "fidelity":
		return true
	}
	return false
}

func NormalizeTheme(theme string) string {
	// ALT-R01
	if theme == "" {
		return "vigilance"
	}
	return theme
}

func PaginateText(value string, maxChars int) []string {
	// ALT-R03
	if maxChars <= 0 {
		maxChars = 160
	}
	runes := []rune(value)
	if len(runes) == 0 {
		return []string{""}
	}
	pages := []string{}
	for len(runes) > maxChars {
		pages = append(pages, string(runes[:maxChars]))
		runes = runes[maxChars:]
	}
	return append(pages, string(runes))
}
