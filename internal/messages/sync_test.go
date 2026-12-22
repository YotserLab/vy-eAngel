package messages

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testLibrarySet(t *testing.T) *LibrarySet {
	t.Helper()
	library, err := ParseLibrary([]byte(validJSON()))
	if err != nil {
		t.Fatalf("ParseLibrary fixture error = %v", err)
	}
	return NewLibrarySet(library)
}

func syncValidJSON() string {
	return `{"version":1,"messages":[{"id":"downloaded","text":"Estejais preparados.","reference":"Lucas 12:40"}]}`
}

func Test_DSK_R12_DSK_R12aSyncUsesHTTPSGETWithFiveSecondTimeout(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		fmt.Fprint(w, syncValidJSON())
	}))
	defer server.Close()

	set := testLibrarySet(t)
	syncer := NewSyncer(server.URL, set, filepath.Join(t.TempDir(), "messages.json"), server.Client())
	if syncer.timeout != 5*time.Second {
		t.Fatalf("timeout = %v, want 5s", syncer.timeout)
	}
	if err := syncer.Download(); err != nil {
		t.Fatalf("Download error = %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("requests = %d, want 1", requests.Load())
	}
}

func Test_DSK_R12_DSK_R12aRejectsPlainHTTPAndOversizedResponses(t *testing.T) {
	set := testLibrarySet(t)
	if err := NewSyncer("http://example.test/messages.json", set, filepath.Join(t.TempDir(), "messages.json"), nil).Download(); err == nil {
		t.Fatal("plain HTTP URL accepted")
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("x", MaxDownloadBytes+1)))
	}))
	defer server.Close()
	err := NewSyncer(server.URL, set, filepath.Join(t.TempDir(), "messages.json"), server.Client()).Download()
	if err == nil {
		t.Fatal("oversized response accepted")
	}
	if got := set.Active(); got.Messages[0].ID != "ap-3-2" {
		t.Fatalf("active library after oversized response = %#v", got.Messages[0])
	}
}

func Test_DSK_R12_DSK_R12bCreatingSyncerMakesNoNetworkRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
	}))
	defer server.Close()
	set := testLibrarySet(t)
	_ = NewSyncer(server.URL, set, filepath.Join(t.TempDir(), "messages.json"), server.Client())
	if requests.Load() != 0 {
		t.Fatalf("requests after construction = %d, want 0", requests.Load())
	}
}

func Test_DSK_R12_DSK_R12cValidDownloadReplacesActiveAndInvalidDoesNot(t *testing.T) {
	validServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, syncValidJSON())
	}))
	defer validServer.Close()
	set := testLibrarySet(t)
	cachePath := filepath.Join(t.TempDir(), "messages.json")
	if err := NewSyncer(validServer.URL, set, cachePath, validServer.Client()).Download(); err != nil {
		t.Fatalf("valid Download error = %v", err)
	}
	if got := set.Active(); len(got.Messages) != 1 || got.Messages[0].ID != "downloaded" {
		t.Fatalf("active library after valid download = %#v", got)
	}

	invalidServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"version":1,"messages":[]}`)
	}))
	defer invalidServer.Close()
	if err := NewSyncer(invalidServer.URL, set, cachePath, invalidServer.Client()).Download(); err == nil {
		t.Fatal("invalid download accepted")
	}
	if got := set.Active(); len(got.Messages) != 1 || got.Messages[0].ID != "downloaded" {
		t.Fatalf("active library after invalid download = %#v", got)
	}
}

func Test_DSK_R12_DSK_R12dConcurrentDownloadSelectionIsIgnored(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		fmt.Fprint(w, syncValidJSON())
	}))
	defer server.Close()

	syncer := NewSyncer(server.URL, testLibrarySet(t), filepath.Join(t.TempDir(), "messages.json"), server.Client())
	first := make(chan error, 1)
	go func() { first <- syncer.Download() }()
	<-entered
	if err := syncer.Download(); !errors.Is(err, ErrSyncInProgress) {
		t.Fatalf("concurrent Download error = %v, want ErrSyncInProgress", err)
	}
	close(release)
	if err := <-first; err != nil {
		t.Fatalf("first Download error = %v", err)
	}
}

func Test_DSK_R12eFetchCustomEnforcesHTTPS(t *testing.T) {
	if _, err := FetchCustom("http://insecure.example.com/m.json", nil); err == nil {
		t.Fatal("plain HTTP must be rejected")
	}
	if _, err := FetchCustom("", nil); err == nil {
		t.Fatal("empty URL must error")
	}
}

func Test_DSK_R12fCustomLibraryMergesWithBuiltin(t *testing.T) {
	embedded, err := EmbeddedLibrary()
	if err != nil {
		t.Fatal(err)
	}
	set := NewLibrarySet(embedded)
	base := len(set.Active().Messages)
	custom := []byte(`{"version":1,"messages":[{"id":"c1","text":"Beba água","reference":"eu"}]}`)
	if err := set.SetCustom(custom); err != nil {
		t.Fatal(err)
	}
	if got := len(set.Active().Messages); got != base+1 {
		t.Fatalf("merged = %d, want %d", got, base+1)
	}
	if set.CustomCount() != 1 {
		t.Fatal("custom count wrong")
	}
}

func Test_DSK_R12fInvalidCustomKeepsPrevious(t *testing.T) {
	embedded, _ := EmbeddedLibrary()
	set := NewLibrarySet(embedded)
	valid := []byte(`{"version":1,"messages":[{"id":"c1","text":"x","reference":"y"}]}`)
	if err := set.SetCustom(valid); err != nil {
		t.Fatal(err)
	}
	if err := set.SetCustom([]byte(`{"version":2,"messages":[]}`)); err == nil {
		t.Fatal("invalid custom must error")
	}
	if set.CustomCount() != 1 {
		t.Fatal("previous custom set must survive an invalid update")
	}
}
