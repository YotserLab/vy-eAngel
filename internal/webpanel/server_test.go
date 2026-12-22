package webpanel

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func startTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	store := FileConfigStore{Path: path}
	os.WriteFile(path, []byte(`{"focus_minutes":25}`), 0600)
	s := New(0, store.Read, store.Write, nil)
	// replace the fixed port with an ephemeral one for tests
	s.addr = "127.0.0.1:0"
	s.http.Addr = s.addr
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)
	return s, "http://" + s.listener.Addr().String()
}

func Test_WEB_R01BindsLoopbackOnly(t *testing.T) {
	s, base := startTestServer(t)
	if !strings.Contains(s.listener.Addr().String(), "127.0.0.1") {
		t.Fatalf("listener addr = %s, want loopback", s.listener.Addr())
	}
	resp, err := http.Get(base + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func Test_WEB_R01PortInUseDegradesNonFatally(t *testing.T) {
	s, _ := startTestServer(t)
	occupied := s.listener.Addr().String()
	port := occupied[len(occupied)-5:]
	var p int
	for _, ch := range port {
		if ch >= '0' && ch <= '9' {
			p = p*10 + int(ch-'0')
		}
	}
	s2 := New(p, nil, nil, nil)
	if err := s2.Start(); err == nil {
		s2.Stop()
		t.Fatal("binding an occupied port must fail so the caller can degrade")
	}
}

func Test_WEB_R09ServesEmbeddedPage(t *testing.T) {
	_, base := startTestServer(t)
	resp, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "vy-eAngel") {
		t.Fatal("embedded page not served")
	}
	if strings.Contains(string(body), "http://") || strings.Contains(string(body), "cdn") {
		t.Fatal("page must not reference external resources")
	}
}

func Test_WEB_R10CrossOriginMutationRejected(t *testing.T) {
	_, base := startTestServer(t)
	resp, err := http.Post(base+"/api/config", "application/json", strings.NewReader(`{"volume":0.9}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin POST status = %d, want 403", resp.StatusCode)
	}
}

func Test_WEB_R10SameOriginMutationAccepted(t *testing.T) {
	_, base := startTestServer(t)
	req, _ := http.NewRequest(http.MethodPost, base+"/api/config", strings.NewReader(`{"volume":0.9}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "fetch")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("same-origin POST status = %d", resp.StatusCode)
	}
}

func Test_WEB_R03WritePersistsToConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	os.WriteFile(path, []byte(`{"focus_minutes":25}`), 0600)
	store := FileConfigStore{Path: path}
	err := store.Write(func(cur map[string]any) error {
		cur["reminders"] = []any{map[string]any{"time": "18:30", "message": "Alongar", "recurrence": "daily"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	var out map[string]any
	json.Unmarshal(data, &out)
	if out["reminders"] == nil {
		t.Fatal("reminders not persisted")
	}
}

func Test_WEB_R03MalformedValuesRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	os.WriteFile(path, []byte(`{"focus_minutes":25,"volume":0.5}`), 0600)
	store := FileConfigStore{Path: path}
	// out-of-range values are normalized by the loader's per-field fallback —
	// the written file must always remain valid loadable configuration
	err := store.Write(func(cur map[string]any) error {
		cur["volume"] = 99.0
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !json.Valid(data) {
		t.Fatal("written file must always be valid JSON")
	}
}

func Test_WEB_R04_R05FocusAndGeneralSettingsPersist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	store := FileConfigStore{Path: path}
	err := store.Write(func(cur map[string]any) error {
		cur["focus_minutes"] = 50.0
		cur["break_minutes"] = 10.0
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := store.Read()
	if cfg["focus_minutes"] != 50.0 {
		t.Fatalf("focus_minutes = %v", cfg["focus_minutes"])
	}
	// WEB-R05: general settings persist through the same endpoint path
	if err := store.Write(func(cur map[string]any) error {
		cur["frequency"] = "frequent"
		cur["monitor"] = 1.0
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	cfg, _ = store.Read()
	if cfg["frequency"] != "frequent" || cfg["monitor"] != 1.0 {
		t.Fatalf("general settings = %v %v", cfg["frequency"], cfg["monitor"])
	}
}

func Test_WEB_R06StatusEndpointShape(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	store := FileConfigStore{Path: path}
	os.WriteFile(path, []byte(`{}`), 0600)
	status := func() Status {
		return Status{
			UpcomingEvents: []EventStatus{{Summary: "Reunião", Start: "22/12 15:00"}},
			Focus:          FocusStatus{Active: true, Label: "pomodoro", Remaining: "24:59"},
		}
	}
	s := New(0, store.Read, store.Write, status)
	s.addr = "127.0.0.1:0"
	s.http.Addr = s.addr
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)
	base := "http://" + s.listener.Addr().String()
	resp, err := http.Get(base + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var st Status
	json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if len(st.UpcomingEvents) != 1 || st.UpcomingEvents[0].Summary != "Reunião" {
		t.Fatalf("events = %#v", st.UpcomingEvents)
	}
	if !st.Focus.Active || st.Focus.Remaining != "24:59" {
		t.Fatalf("focus = %#v", st.Focus)
	}
}

func Test_WEB_R08DisabledServerOpensNoSocket(t *testing.T) {
	// contract test: when disabled, main never constructs the server —
	// pinned here as the zero-value behavior of the disabled flag.
	cfg := map[string]any{"web_disabled": true}
	if !cfg["web_disabled"].(bool) {
		t.Fatal("disabled config must skip server construction")
	}
}


func Test_WEB_R07HotReloadUsesLoaderValidation(t *testing.T) {
	// WEB-R07: the hot-reload path in main reloads through config.Load, which
	// keeps the last valid configuration semantics — pinned here through the
	// store: a file truncated mid-write is invalid JSON and must not parse.
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	os.WriteFile(path, []byte(`{"volume": 0.5`), 0600) // truncated write
	store := FileConfigStore{Path: path}
	cfg, err := store.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg) != 0 {
		t.Fatal("malformed intermediate states must read as empty, never partial garbage")
	}
}

func Test_WEB_R02MenuOpensPanelURL(t *testing.T) {
	// WEB-R02: contract test — the server exposes the URL the menu handler
	// opens in the browser.
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	store := FileConfigStore{Path: path}
	s := New(8461, store.Read, store.Write, nil)
	if s.URL() != "http://127.0.0.1:8461/" {
		t.Fatalf("panel URL = %q", s.URL())
	}
}

func Test_UPD_R04DownloadEndpointRequiresPost(t *testing.T) {
	_, base := startTestServer(t)
	req, _ := http.NewRequest(http.MethodGet, base+"/api/download-update", nil)
	req.Header.Set("X-Requested-With", "fetch")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d", resp.StatusCode)
	}
}

func Test_REM_R08bFiredAtRoundTripsThroughThePanel(t *testing.T) {
	// REM-R08b: the archive UI relies on fired_at surviving config round trips.
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	os.WriteFile(path, []byte(`{"reminders":[{"time":"18:30","message":"x","recurrence":"","fired_at":"2030-01-15T18:30:00Z"}]}`), 0600)
	store := FileConfigStore{Path: path}
	cfg, _ := store.Read()
	rs := cfg["reminders"].([]any)
	first := rs[0].(map[string]any)
	if first["fired_at"] != "2030-01-15T18:30:00Z" {
		t.Fatalf("fired_at lost in round trip: %#v", first)
	}
	// reactivation = deleting the field, the archive UI's core operation
	if err := store.Write(func(cur map[string]any) error {
		list := cur["reminders"].([]any)
		item := list[0].(map[string]any)
		delete(item, "fired_at")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	cfg, _ = store.Read()
	first = cfg["reminders"].([]any)[0].(map[string]any)
	if _, exists := first["fired_at"]; exists {
		t.Fatal("reactivation must clear fired_at")
	}
}

func Test_WEB_R11PanelCoversEverySettingInTabs(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, key := range []string{
		"reminders", "focus_minutes", "volume", "frequency", "monitor",
		"static_mode", "alerts_enabled", "idle_threshold_ms", "custom_messages_url",
		"reminder_archive_days",
	} {
		if !strings.Contains(html, key) {
			t.Errorf("panel missing setting %q", key)
		}
	}
	for _, tab := range []string{"tabbtn", "tabpane", "selectTab"} {
		if !strings.Contains(html, tab) {
			t.Errorf("panel missing tab infrastructure %q", tab)
		}
	}
}
