package updates

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func Test_UPD_R02SemverStrictComparison(t *testing.T) {
	cases := []struct {
		current, remote string
		want            bool
	}{
		{"0.3.0", "v0.3.1", true},
		{"0.3.0", "v0.4.0", true},
		{"0.3.0", "v1.0.0", true},
		{"0.3.0", "v0.3.0", false},
		{"0.3.0", "v0.2.9", false},
		{"0.3.0", "garbage", false},
		{"dev", "v9.9.9", false},
		{"0.3.0", "", false},
	}
	for _, c := range cases {
		if got := Newer(c.current, c.remote); got != c.want {
			t.Errorf("Newer(%q,%q) = %v, want %v", c.current, c.remote, got, c.want)
		}
	}
}

func Test_UPD_R01CheckDegradesSilentlyOnNetworkFailure(t *testing.T) {
	c := NewChecker()
	c.APIURL = "http://127.0.0.1:1/unreachable"
	if rel := c.Check(); rel != nil {
		t.Fatal("unreachable endpoint must yield no release and no error")
	}
}

func Test_UPD_R01CheckParsesRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v9.9.9",
			"html_url": "https://example.com/rel",
			"assets":   []map[string]any{{"name": "vy-eangel-linux-amd64", "browser_download_url": "https://x/bin", "size": 123}},
		})
	}))
	defer srv.Close()
	c := NewChecker()
	c.APIURL = srv.URL
	rel := c.Check()
	if rel == nil || rel.TagName != "v9.9.9" {
		t.Fatalf("rel = %#v", rel)
	}
}

func Test_UPD_R01Non200YieldsNothing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden) // rate limited
	}))
	defer srv.Close()
	c := NewChecker()
	c.APIURL = srv.URL
	if c.Check() != nil {
		t.Fatal("rate-limited response must degrade silently")
	}
}

func Test_UPD_R03cTagAlertsOnceEver(t *testing.T) {
	s := State{}
	if !s.ShouldAlertTag("v0.3.1") {
		t.Fatal("first time seeing a tag should alert")
	}
	s.LastNotifiedTag = "v0.3.1"
	if s.ShouldAlertTag("v0.3.1") {
		t.Fatal("same tag must never alert twice")
	}
	if !s.ShouldAlertTag("v0.3.2") {
		t.Fatal("a newer different tag should alert again")
	}
}

func Test_UPD_R04AssetForPlatform(t *testing.T) {
	rel := &Release{TagName: "v1.0.0"}
	rel.Assets = append(rel.Assets,
		struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
			Size               int64  `json:"size"`
		}{"vy-eangel-linux-amd64", "https://x/linux", 100},
	)
	rel.Assets = append(rel.Assets, rel.Assets[0])
	rel.Assets[1] = struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	}{"vy-eangel-windows-amd64.zip", "https://x/win.zip", 200}
	name, url, size, err := AssetForPlatform(rel, "linux", "amd64")
	if err != nil || name != "vy-eangel-linux-amd64" || size != 100 {
		t.Fatalf("linux pick: %q %q %d %v", name, url, size, err)
	}
	name, _, _, _ = AssetForPlatform(rel, "windows", "amd64")
	if name != "vy-eangel-windows-amd64.zip" {
		t.Fatalf("windows pick: %q", name)
	}
	if _, _, _, err := AssetForPlatform(rel, "darwin", "arm64"); err == nil {
		t.Fatal("unsupported platform must error")
	}
}
