package messages

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	MaxDownloadBytes = 65536
	DownloadTimeout  = 5 * time.Second
)

var (
	ErrNoSyncURL      = errors.New("message download URL is empty")
	ErrSyncInProgress = errors.New("message synchronization already running")
)

type Syncer struct {
	url       string
	library   *LibrarySet
	cachePath string
	client    *http.Client
	timeout   time.Duration

	mu      sync.Mutex
	running bool
}

func NewSyncer(url string, library *LibrarySet, cachePath string, client *http.Client) *Syncer {
	if client == nil {
		client = &http.Client{}
	}
	configured := *client
	// DSK-R12a
	configured.Timeout = DownloadTimeout
	return &Syncer{url: url, library: library, cachePath: cachePath, client: &configured, timeout: DownloadTimeout}
}

func (s *Syncer) Download() error {
	// DSK-R12
	// DSK-R10
	if s.url == "" {
		return ErrNoSyncURL
	}
	// DSK-R12a
	if !strings.HasPrefix(strings.ToLower(s.url), "https://") {
		return fmt.Errorf("message download URL must use HTTPS")
	}
	if s.library == nil {
		return fmt.Errorf("message library set is nil")
	}

	s.mu.Lock()
	// DSK-R12d
	if s.running {
		s.mu.Unlock()
		return ErrSyncInProgress
	}
	s.running = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	// DSK-R12b
	request, err := http.NewRequest(http.MethodGet, s.url, nil)
	if err != nil {
		return fmt.Errorf("create message download request: %w", err)
	}
	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("download messages: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("download messages: HTTP status %d", response.StatusCode)
	}

	// DSK-R12a
	data, err := io.ReadAll(io.LimitReader(response.Body, MaxDownloadBytes+1))
	if err != nil {
		return fmt.Errorf("read downloaded messages: %w", err)
	}
	if len(data) > MaxDownloadBytes {
		return fmt.Errorf("downloaded messages exceed %d bytes", MaxDownloadBytes)
	}

	// DSK-R12c
	candidate, err := ParseLibrary(data)
	if err != nil {
		return err
	}
	// DSK-R13
	if err := SaveCachedLibrary(s.cachePath, candidate); err != nil {
		return err
	}
	// DSK-R12c
	return s.library.Replace(data)
}

// FetchCustom downloads a custom messages library enforcing the same HTTPS,
// timeout and size constraints as manual sync (DSK-R12e).
func FetchCustom(url string, client *http.Client) ([]byte, error) {
	if url == "" {
		return nil, ErrNoSyncURL
	}
	if !strings.HasPrefix(strings.ToLower(url), "https://") {
		return nil, fmt.Errorf("custom messages URL must use HTTPS")
	}
	if client == nil {
		client = &http.Client{Timeout: DownloadTimeout}
	}
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("custom messages download: %s", response.Status)
	}
	return io.ReadAll(io.LimitReader(response.Body, MaxDownloadBytes+1))
}
