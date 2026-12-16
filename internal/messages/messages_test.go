package messages

import (
	"strings"
	"testing"
)

func validJSON() string {
	return `{"version":1,"messages":[{"id":"ap-3-2","text":"Vigia e fortalece o que resta.","reference":"Apocalipse 3:2"}]}`
}

func Test_DSK_R07_DSK_R07aAcceptsValidVersionedLibrary(t *testing.T) {
	library, err := ParseLibrary([]byte(validJSON()))
	if err != nil {
		t.Fatalf("ParseLibrary error = %v", err)
	}
	if library.Version != 1 || len(library.Messages) != 1 {
		t.Fatalf("library = %#v, want version 1 with one message", library)
	}
}

func Test_DSK_R07_DSK_R07aRejectsInvalidLibraries(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{name: "wrong version", json: `{"version":2,"messages":[{"id":"a","text":"b","reference":"c"}]}`},
		{name: "empty list", json: `{"version":1,"messages":[]}`},
		{name: "empty id", json: `{"version":1,"messages":[{"id":"","text":"b","reference":"c"}]}`},
		{name: "empty text", json: `{"version":1,"messages":[{"id":"a","text":"","reference":"c"}]}`},
		{name: "empty reference", json: `{"version":1,"messages":[{"id":"a","text":"b","reference":""}]}`},
		{name: "duplicate ids", json: `{"version":1,"messages":[{"id":"a","text":"b","reference":"c"},{"id":"a","text":"d","reference":"e"}]}`},
		{name: "long id", json: `{"version":1,"messages":[{"id":"` + strings.Repeat("a", 65) + `","text":"b","reference":"c"}]}`},
		{name: "long text", json: `{"version":1,"messages":[{"id":"a","text":"` + strings.Repeat("b", 501) + `","reference":"c"}]}`},
		{name: "long reference", json: `{"version":1,"messages":[{"id":"a","text":"b","reference":"` + strings.Repeat("c", 41) + `"}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseLibrary([]byte(tt.json)); err == nil {
				t.Fatal("ParseLibrary accepted invalid library")
			}
		})
	}
}

func Test_DSK_R07_DSK_R07bInvalidDataDoesNotReplaceActiveLibrary(t *testing.T) {
	valid, err := ParseLibrary([]byte(validJSON()))
	if err != nil {
		t.Fatalf("ParseLibrary valid fixture error = %v", err)
	}
	set := NewLibrarySet(valid)

	if err := set.Replace([]byte(`{"version":1,"messages":[]}`)); err == nil {
		t.Fatal("Replace accepted invalid data")
	}
	if got := set.Active(); len(got.Messages) != 1 || got.Messages[0].ID != "ap-3-2" {
		t.Fatalf("active library after invalid replace = %#v, want original", got)
	}
}

func Test_DSK_R07_DSK_R07cEmbeddedLibraryHasRequiredBiblicalCoverage(t *testing.T) {
	library, err := EmbeddedLibrary()
	if err != nil {
		t.Fatalf("EmbeddedLibrary error = %v", err)
	}
	if len(library.Messages) < 8 {
		t.Fatalf("embedded library has %d messages, want at least 8", len(library.Messages))
	}
	revelation := 0
	for _, message := range library.Messages {
		if strings.HasPrefix(message.Reference, "Apocalipse") {
			revelation++
		}
	}
	if revelation*2 < len(library.Messages) {
		t.Fatalf("Revelation messages = %d of %d, want at least half", revelation, len(library.Messages))
	}
}

func Test_ALT_R01MissingThemeDefaultsToVigilanceAndInvalidThemeRejected(t *testing.T) {
	if NormalizeTheme("") != "vigilance" {
		t.Fatal("missing theme did not default to vigilance")
	}
	bad := `{"version":1,"messages":[{"id":"a","text":"b","reference":"c","theme":"unknown"}]}`
	if _, err := ParseLibrary([]byte(bad)); err == nil {
		t.Fatal("invalid theme accepted")
	}
}

func Test_ALT_R03LongTextPaginatesInto160CharacterPages(t *testing.T) {
	pages := PaginateText(strings.Repeat("a", 330), 160)
	if len(pages) != 3 || len([]rune(pages[0])) != 160 || len([]rune(pages[2])) != 10 {
		t.Fatalf("pages=%d lengths invalid", len(pages))
	}
}
