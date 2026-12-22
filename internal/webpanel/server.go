// Package webpanel implements the loopback-only control panel server.
package webpanel

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

//go:embed assets/index.html
var assets embed.FS

// ConfigWriter persists validated configuration (wired to config.Save).
type ConfigWriter func(mutate func(map[string]any) error) error

// StatusProvider feeds the live status endpoint (WEB-R06).
type StatusProvider func() Status

type Status struct {
	UpcomingEvents []EventStatus `json:"upcoming_events"`
	Focus          FocusStatus   `json:"focus"`
	// UPD-R03: discrete non-repetitive notification surfaces.
	// UPD-R03a: panel banner data.
	Update *UpdateStatus `json:"update,omitempty"`
}

type UpdateStatus struct {
	Tag        string `json:"tag"`
	URL        string `json:"url"`
	AssetName  string `json:"asset_name"`
	AssetSize  int64  `json:"asset_size"`
}

type EventStatus struct {
	Summary string `json:"summary"`
	Start   string `json:"start"`
}

type FocusStatus struct {
	Active    bool   `json:"active"`
	Label     string `json:"label"`
	Remaining string `json:"remaining"`
}

// Server is the embedded panel HTTP server (WEB-R01).
type Server struct {
	addr     string
	status   StatusProvider
	writeCfg ConfigWriter
	readCfg  func() (map[string]any, error)
	http     *http.Server
	listener net.Listener
	download DownloadFunc
}

func New(port int, readCfg func() (map[string]any, error), writeCfg ConfigWriter, status StatusProvider) *Server {
	// WEB-R01: loopback only, never external interfaces.
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	s := &Server{addr: addr, status: status, writeCfg: writeCfg, readCfg: readCfg}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/download-update", s.handleDownloadUpdate)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// Start binds the listener; a port already in use is a non-fatal error
// the caller logs while the pet keeps running (WEB-R01).
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.listener = ln
	go func() { _ = s.http.Serve(ln) }()
	return nil
}

func (s *Server) Stop() { _ = s.http.Close() }

func (s *Server) URL() string { return "http://" + s.addr + "/" }

// WEB-R09: the page is a single embedded dependency-free HTML file.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := assets.ReadFile("assets/index.html")
	if err != nil {
		http.Error(w, "asset missing", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

// REM-R08b: the archive section in the embedded page operates purely through
// fired_at field mutations on this endpoint.
// WEB-R03/WEB-R04/WEB-R05: a single validated patch endpoint backs the
// reminders CRUD, focus durations and general settings editors.
// WEB-R10: mutating endpoints require a same-origin fetch header.
func sameOrigin(r *http.Request) bool {
	if r.Method == http.MethodGet {
		return true
	}
	// browsers always send this on fetch/XHR POSTs; curl users can add it
	return r.Header.Get("X-Requested-With") == "fetch" || r.Header.Get("Sec-Fetch-Site") == "same-origin"
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if s.status == nil {
		writeJSON(w, Status{})
		return
	}
	writeJSON(w, s.status())
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "cross-origin rejected", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodGet {
		cfg, err := s.readCfg()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, cfg)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var patch map[string]any
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if err := s.writeCfg(func(current map[string]any) error {
		for k, v := range patch {
			current[k] = v
		}
		return nil
	}); err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			http.Error(w, ve.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// DownloadFunc performs the platform asset download into the user
// downloads directory (UPD-R04), returning the saved path.
type DownloadFunc func() (string, error)

func (s *Server) SetDownloadFunc(f DownloadFunc) { s.download = f }

// UPD-R04: assisted download — saves the asset, never self-updates.
func (s *Server) handleDownloadUpdate(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "cross-origin rejected", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.download == nil {
		http.Error(w, "no update available", http.StatusNotFound)
		return
	}
	path, err := s.download()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "path": path})
}

// ValidationError marks user-input validation failures (400 vs 500).
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
