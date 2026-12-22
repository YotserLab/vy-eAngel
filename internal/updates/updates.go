// Package updates implements the notification-only update checker.
package updates

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const APIURL = "https://api.github.com/repos/YotserLab/vy-eAngel/releases/latest"

// Release mirrors the GitHub latest-release payload.
type Release struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	} `json:"assets"`
}

// Checker queries the releases API with strict timeouts (UPD-R01).
type Checker struct {
	APIURL  string
	Client  *http.Client
	now     func() time.Time
	lastCheck time.Time
	latest  *Release
}

func NewChecker() *Checker {
	return &Checker{
		APIURL: APIURL,
		Client: &http.Client{Timeout: 5 * time.Second},
		now:    time.Now,
	}
}

// Due reports whether a check should run — once at startup then every
// 24 hours (UPD-R01).
func (c *Checker) Due() bool {
	return c.latest == nil || c.now().Sub(c.lastCheck) >= 24*time.Hour
}

// Check queries the API; failures degrade silently returning no release
// and no error surfaced to the user (UPD-R01).
func (c *Checker) Check() *Release {
	c.lastCheck = c.now()
	url := c.APIURL
	if url == "" {
		url = APIURL
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil || rel.TagName == "" {
		return nil
	}
	c.latest = &rel
	return &rel
}

// Newer reports whether remote tag is strictly newer than the embedded
// semver version (UPD-R02). Unparsable inputs never count as newer.
func Newer(current, remote string) bool {
	cv, ok1 := parseSemver(current)
	rv, ok2 := parseSemver(strings.TrimPrefix(remote, "v"))
	if !ok1 || !ok2 {
		return false
	}
	for i := 0; i < 3; i++ {
		if rv[i] != cv[i] {
			return rv[i] > cv[i]
		}
	}
	return false
}

func parseSemver(v string) ([3]int, bool) {
	v = strings.TrimPrefix(v, "v")
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// State tracks the once-per-tag notification persistence (UPD-R03c).
type State struct {
	LastNotifiedTag string `json:"last_notified_tag"`
}

// ShouldAlertTag reports whether this tag was never announced.
func (s State) ShouldAlertTag(tag string) bool {
	return tag != "" && s.LastNotifiedTag != tag
}

// AssetForPlatform picks the correct download asset (UPD-R04).
func AssetForPlatform(rel *Release, goos, goarch string) (name, url string, size int64, err error) {
	if rel == nil {
		return "", "", 0, fmt.Errorf("no release")
	}
	var want string
	switch {
	case goos == "linux" && goarch == "amd64":
		want = "linux-amd64"
	case goos == "windows" && goarch == "amd64":
		want = "windows-amd64.zip"
	case goos == "windows" && goarch == "386":
		want = "windows-386.zip"
	case goos == "windows" && goarch == "arm64":
		want = "windows-arm64.zip"
	default:
		return "", "", 0, fmt.Errorf("unsupported platform %s/%s", goos, goarch)
	}
	for _, a := range rel.Assets {
		if strings.Contains(a.Name, want) {
			return a.Name, a.BrowserDownloadURL, a.Size, nil
		}
	}
	return "", "", 0, fmt.Errorf("asset %s not found in release", want)
}
