package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"runtime"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/yotserlab/vy-eangel/internal/audio"
	"github.com/yotserlab/vy-eangel/internal/clipboard"
	"github.com/yotserlab/vy-eangel/internal/config"
	"github.com/yotserlab/vy-eangel/internal/desktop"
	"github.com/yotserlab/vy-eangel/internal/messages"
	"github.com/yotserlab/vy-eangel/internal/pet"
	"github.com/yotserlab/vy-eangel/internal/reminders"
	"github.com/yotserlab/vy-eangel/internal/tray"
	"github.com/yotserlab/vy-eangel/internal/updates"
	"github.com/yotserlab/vy-eangel/internal/webpanel"
	"github.com/yotserlab/vy-eangel/internal/window"
)

type cliOptions struct {
	TestAlert bool
	ExitAfter time.Duration
	NoTray    bool
	NoPerch   bool
	Opaque    bool
}

func parseCLI(args []string) (cliOptions, error) {
	var opts cliOptions
	fs := flag.NewFlagSet("vy-eangel", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	// INT-R12
	fs.BoolVar(&opts.TestAlert, "test-alert", false, "show one alert preview after startup")
	fs.DurationVar(&opts.ExitAfter, "exit-after", 0, "exit after a diagnostic duration")
	fs.BoolVar(&opts.NoTray, "no-tray", false, "disable tray integration")
	fs.BoolVar(&opts.NoPerch, "no-perch", false, "disable experimental window perching")
	fs.BoolVar(&opts.Opaque, "opaque", false, "disable window transparency fallback")
	if err := fs.Parse(args); err != nil {
		return cliOptions{}, err
	}
	return opts, nil
}

func run(args []string) error {
	const fallbackScreenW, fallbackScreenH = 800, 600
	opts, err := parseCLI(args)
	if err != nil {
		return err
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	game, err := pet.NewGame(fallbackScreenW, fallbackScreenH, rng)
	if err != nil {
		return fmt.Errorf("create angel pet: %w", err)
	}

	exitRequests := make(chan struct{}, 1)
	requestExit := func() {
		select {
		case exitRequests <- struct{}{}:
		default:
		}
	}
	game.SetExitRequestSource(func() bool {
		select {
		case <-exitRequests:
			return true
		default:
			return false
		}
	})

	configPath, _ := config.Path()
	cfg := config.Load(configPath)
	// WEB-R07: shared configuration cell — the hot-reload watcher and the
	// web panel mutate it, and closures read the current snapshot.
	var cfgMu sync.RWMutex
	currentCfg := func() config.Config {
		cfgMu.RLock()
		defer cfgMu.RUnlock()
		return cfg
	}
	alertSettings := desktop.NewAlertSettings()
	var updateMu sync.RWMutex
	var availableUpdate *updates.Release
	updateAvailable := func() *updates.Release {
		updateMu.RLock()
		defer updateMu.RUnlock()
		return availableUpdate
	}

	applyProfile := func() {
		min, max := 120*time.Second, 300*time.Second
		if cfg.Frequency == "normal" {
			min, max = 60*time.Second, 180*time.Second
		}
		if cfg.Frequency == "frequent" {
			min, max = 30*time.Second, 90*time.Second
		}
		alertSettings.SetProfile(uint64(cfg.IdleThresholdMS), min, max)
		alertSettings.SetEnabled(cfg.AlertsEnabled)
		alertSettings.SetContent(cfg.ThemeFilter, cfg.QuietEnabled, cfg.QuietStart, cfg.QuietEnd)
	}
	applyProfile()
	game.SetMonitorIndex(cfg.Monitor)
	game.SetAlertAudio(audio.NewPlayer(cfg.SoundEnabled, cfg.Volume))
	if !opts.NoPerch && !window.IsWayland() {
		game.SetWindowPercher(window.NewPercher(window.NewPlatformProvider()))
	}
	cachePath, cacheErr := messages.DefaultCachePath()
	if cacheErr != nil {
		cachePath = ""
	}
	var librarySet *messages.LibrarySet
	var syncer *messages.Syncer
	// DSK-R13
	if library, err := messages.LoadPreferredLibrary(cachePath); err == nil {
		librarySet = messages.NewLibrarySet(library)
		syncer = messages.NewSyncer(tray.MessageDownloadURL, librarySet, cachePath, nil)
	}
	// DSK-R12e: custom messages URL fetched at startup and every 6 hours.
	if librarySet != nil && cachePath != "" {
		customCache := cachePath + ".custom"
		// warm start from the last valid cache (DSK-R12f)
		if data, err := os.ReadFile(customCache); err == nil {
			_ = librarySet.SetCustom(data)
		}
		go func() {
			for {
				if c := currentCfg(); c.CustomMessagesURL != "" {
					if data, err := messages.FetchCustom(c.CustomMessagesURL, nil); err == nil {
						if err := librarySet.SetCustom(data); err == nil {
							_ = os.WriteFile(customCache, data, 0o600)
						}
						// invalid content degrades keeping builtin + last cache (DSK-R12f)
					}
				}
				time.Sleep(6 * time.Hour)
			}
		}()
	}
	downloadMessages := func() {
		// DSK-R12b
		if syncer != nil {
			go func() {
				_ = syncer.Download()
			}()
		}
	}

	// MNU-R03: menu dispatch; exit uses the same shutdown path as Ctrl+RMB.
	game.SetMenuHandler(func(action pet.MenuAction) {
		switch action {
		case pet.MenuActionExit:
			requestExit()
		case pet.MenuActionTestAlert:
			alertSettings.RequestPreview()
		case pet.MenuActionCopyReference:
			// MNU-R06: copy degrades non-fatally — on failure or empty
			// reference the menu reopens with visible feedback.
			ref := game.AlertReference()
			err := tray.CopyReference(ref, clipboard.CopyText)
			if err != nil {
				menu := game.Menu()
				menu.Open()
				if ref == "" {
					menu.SetFeedback("nenhum alerta exibido ainda")
				} else {
					menu.SetFeedback("area de transferencia indisponivel")
				}
			}
		case pet.MenuActionPause30:
			// MNU-R05a: 30-minute pause with automatic expiry.
			alertSettings.PauseFor(30*time.Minute, time.Now())
		case pet.MenuActionPet:
			// MNU-R07
			game.StartAffection()
		case pet.MenuActionAbout:
			// MNU-R08
			game.ShowAbout([]string{"vy-eAngel", "v" + version, "github.com/YotserLab/vy-eAngel"})
		case pet.MenuActionPomodoro:
			// POM-R01
			game.Focus().StartPomodoro(cfg.FocusMinutes)
		case pet.MenuActionBreak:
			// POM-R04c: breaks start only by explicit user choice.
			game.Focus().StartBreak(game.Focus().SuggestedBreakMinutes(cfg.BreakMinutes, cfg.LongBreakMinutes))
		case pet.MenuActionTimer5:
			game.Focus().StartTimer(5)
		case pet.MenuActionTimer10:
			game.Focus().StartTimer(10)
		case pet.MenuActionTimer15:
			game.Focus().StartTimer(15)
		case pet.MenuActionTimer30:
			game.Focus().StartTimer(30)
		case pet.MenuActionStopwatch:
			// POM-R06
			game.Focus().StartStopwatch()
		case pet.MenuActionStopFocus:
			game.Focus().Stop()
		case pet.MenuActionOpenUpdate:
			// UPD-R03b: open the release page in the default browser.
			if rel := updateAvailable(); rel != nil {
				if path, err := exec.LookPath("xdg-open"); err == nil {
					_ = exec.Command(path, rel.HTMLURL).Start()
				}
			}
		case pet.MenuActionWebPanel:
			// WEB-R02: open the panel in the default browser; failures degrade non-fatally.
			if panelURL != "" {
				for _, candidate := range []string{"xdg-open", "gio"} {
					if path, err := exec.LookPath(candidate); err == nil {
						var cmd *exec.Cmd
						if candidate == "gio" {
							cmd = exec.Command(path, "open", panelURL)
						} else {
							cmd = exec.Command(path, panelURL)
						}
						if err := cmd.Start(); err == nil {
							break
						}
					}
				}
			}
		}
	})
	game.SetUpdateAvailabilitySource(func() bool { return updateAvailable() != nil })
	game.SetFocusDurations(cfg.FocusMinutes, cfg.BreakMinutes, cfg.LongBreakMinutes)
	// PET-R07b
	game.SetStaticMode(cfg.StaticMode)
	// MON-R01
	game.SetMonitorDetector(desktop.DetectMonitorLayout)

	// REM-R01/REM-R02: reminders from ICS calendars and local config.
	var reminderWatcher *reminders.Watcher
	{
		home, _ := os.UserHomeDir()
		paths := reminders.DefaultICSSearchPaths(home, cfg.ReminderICSPaths)
		reminderWatcher = reminders.NewWatcher(paths, time.Now)
		scheduler := reminders.NewScheduler(cfg.ReminderLeadMinutes, time.Now)
		game.SetReminderChecker(func() string {
			// REM-R07: vigilance pause suppresses reminder alerts too.
			if alertSettings.Paused(time.Now()) {
				return ""
			}
			c := currentCfg()
			reminderWatcher.RefreshPaths(reminders.DefaultICSSearchPaths(home, c.ReminderICSPaths))
			if text, fire := scheduler.Due(reminderWatcher.Events()); fire {
				return text
			}
			local := make([]reminders.LocalReminder, 0, len(c.Reminders))
			for _, r := range c.Reminders {
				local = append(local, reminders.LocalReminder{Time: r.Time, Message: r.Message, Recurrence: r.Recurrence, FiredAt: r.FiredAt})
			}
			text, fire, idx := scheduler.DueLocalKeyed(local)
			if fire {
				// REM-R08a: persist the fired timestamp on one-time reminders.
				if idx >= 0 && idx < len(c.Reminders) && c.Reminders[idx].Recurrence == "" {
					c.Reminders[idx].FiredAt = time.Now().Format(time.RFC3339)
					cfgMu.Lock()
					cfg = c
					cfgMu.Unlock()
					_ = config.Save(configPath, c)
				}
				return text
			}
			// REM-R08c: auto-purge fired reminders past the retention window.
			purged := false
			for _, i := range reminders.Purgeable(local, c.ReminderArchiveDays, time.Now()) {
				_ = i
				purged = true
			}
			if purged {
				keep := make([]config.LocalReminder, 0, len(c.Reminders))
				purgeSet := map[int]bool{}
				for _, i := range reminders.Purgeable(local, c.ReminderArchiveDays, time.Now()) {
					purgeSet[i] = true
				}
				for i, r := range c.Reminders {
					if !purgeSet[i] {
						keep = append(keep, r)
					}
				}
				c.Reminders = keep
				cfgMu.Lock()
				cfg = c
				cfgMu.Unlock()
				_ = config.Save(configPath, c)
			}
			return ""
		})
	}

	// UPD-R01: background update checking, notification-only.
	if !cfg.UpdateCheckDisabled {
		checker := updates.NewChecker()
		go func() {
			for {
				if checker.Due() {
					if rel := checker.Check(); rel != nil && updates.Newer(version, rel.TagName) {
						updateMu.Lock()
						availableUpdate = rel
						updateMu.Unlock()
						// UPD-R03c: each tag announces at most once ever.
						c := currentCfg()
						if c.UpdateLastNotifiedTag != rel.TagName {
							c.UpdateLastNotifiedTag = rel.TagName
							cfgMu.Lock()
							cfg = c
							cfgMu.Unlock()
							_ = config.Save(configPath, c)
							if alertSettings.Paused(time.Now()) == false {
								game.NotifyInfo("Nova versão " + rel.TagName + " disponivel — veja o painel de controle.")
							}
						}
					}
				}
				time.Sleep(time.Hour)
			}
		}()
	}

	// WEB-R01/WEB-R08: loopback-only control panel, enabled by default.
	if !cfg.WebDisabled {
		store := webpanel.FileConfigStore{Path: configPath}
		status := func() webpanel.Status {
			st := webpanel.Status{}
			now := time.Now()
			for _, ev := range reminderWatcher.Events() {
				for _, start := range ev.Occurrences(now, 8*24*time.Hour) {
					if start.Before(now) {
						continue
					}
					st.UpcomingEvents = append(st.UpcomingEvents, webpanel.EventStatus{Summary: ev.Summary, Start: start.Format("02/01 15:04")})
					break
				}
				if len(st.UpcomingEvents) >= 8 {
					break
				}
			}
			if game.Focus().Active() {
				st.Focus = webpanel.FocusStatus{Active: true, Label: game.Focus().Kind().Label(), Remaining: game.Focus().Display()}
			}
			// UPD-R03a: banner data while an update is available.
			if rel := updateAvailable(); rel != nil {
				us := &webpanel.UpdateStatus{Tag: rel.TagName, URL: rel.HTMLURL}
				if name, _, size, err := updates.AssetForPlatform(rel, runtime.GOOS, runtime.GOARCH); err == nil {
					us.AssetName = name
					us.AssetSize = size
				}
				st.Update = us
			}
			return st
		}
		panel := webpanel.New(cfg.WebPort, store.Read, store.Write, status)
		// UPD-R04: assisted download into the user downloads directory.
		panel.SetDownloadFunc(func() (string, error) {
			rel := updateAvailable()
			if rel == nil {
				return "", fmt.Errorf("no update available")
			}
			name, url, size, err := updates.AssetForPlatform(rel, runtime.GOOS, runtime.GOARCH)
			if err != nil {
				return "", err
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			dest := filepath.Join(home, "Downloads", name)
			client := &http.Client{Timeout: 2 * time.Minute}
			resp, err := client.Get(url)
			if err != nil {
				return "", err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return "", fmt.Errorf("download failed: %s", resp.Status)
			}
			data, err := io.ReadAll(resp.Body)
			if err != nil {
				return "", err
			}
			if size > 0 && int64(len(data)) != size {
				return "", fmt.Errorf("size mismatch: got %d want %d", len(data), size)
			}
			if err := os.WriteFile(dest, data, 0o755); err != nil {
				return "", err
			}
			return dest, nil
		})
		if err := panel.Start(); err != nil {
			// WEB-R01: occupied port degrades non-fatally.
			log.Printf("web panel unavailable: %v", err)
		} else {
			defer panel.Stop()
			log.Printf("web panel at %s", panel.URL())
			panelURL = panel.URL()
		}
	}

	// WEB-R07: hot reload — pick up config changes from the panel or
	// manual editing, ignoring malformed intermediate states.
	go func() {
		var lastMod time.Time
		if fi, err := os.Stat(configPath); err == nil {
			lastMod = fi.ModTime()
		}
		for range time.Tick(3 * time.Second) {
			fi, err := os.Stat(configPath)
			if err != nil || !fi.ModTime().After(lastMod) {
				continue
			}
			lastMod = fi.ModTime()
			next := config.Load(configPath)
			data, rerr := os.ReadFile(configPath)
			if rerr != nil || !json.Valid(data) {
				continue
			}
			cfgMu.Lock()
			cfg = next
			cfgMu.Unlock()
			applyProfile()
			game.SetFocusDurations(next.FocusMinutes, next.BreakMinutes, next.LongBreakMinutes)
			game.SetStaticMode(next.StaticMode)
		}
	}()

	// DSK-R08
	// DSK-R10
	if !opts.NoTray {
		trayHandle, trayErr := tray.StartPlatform(requestExit, downloadMessages, tray.MessageDownloadURL != "", func(action tray.SettingsAction) {
			switch action {
			case tray.ActionToggleAlerts:
				cfg.AlertsEnabled = alertSettings.ToggleEnabled()
			case tray.ActionThreshold30:
				cfg.IdleThresholdMS = 30000
			case tray.ActionThreshold60:
				cfg.IdleThresholdMS = 60000
			case tray.ActionThreshold120:
				cfg.IdleThresholdMS = 120000
			case tray.ActionFrequencySparse:
				cfg.Frequency = "sparse"
			case tray.ActionFrequencyNormal:
				cfg.Frequency = "normal"
			case tray.ActionFrequencyFrequent:
				cfg.Frequency = "frequent"
			case tray.ActionTestAlert:
				alertSettings.RequestPreview()
			case tray.ActionCopyReference:
				ref := game.AlertReference()
				// INT-R15
				_ = tray.CopyReference(ref, clipboard.CopyText)
			}
			applyProfile()
			_ = config.Save(configPath, cfg)
		})
		if trayErr == nil && trayHandle != nil {
			defer trayHandle.Close()
		}
	}

	// DSK-R02b
	if idleSource, err := desktop.NewPlatformIdleSource(); err == nil && librarySet != nil {
		poller := desktop.NewIdlePoller(idleSource, time.Now)
		scheduler := desktop.NewAlertScheduler(rng, time.Now)
		scheduler.SetSettings(alertSettings)
		game.SetAlertController(desktop.NewAlertController(poller, scheduler, librarySet))
	}
	// INT-R12
	if opts.TestAlert {
		alertSettings.RequestPreview()
	}
	if opts.ExitAfter > 0 {
		time.AfterFunc(opts.ExitAfter, requestExit)
	}

	if opts.Opaque {
		game.SetOpaqueBackground()
	}
	ebiten.SetWindowSize(pet.WindowWidth, pet.WindowHeight)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)

	// PET-R12: transparency requires OpenGL on Windows and compositor support on
	// Linux; when the transparent window fails to initialize, relaunch once in
	// opaque mode instead of dying at startup. A fresh process is used because
	// Ebitengine does not reliably support re-running the game after a failed
	// graphics initialization.
	op := &ebiten.RunGameOptions{
		ScreenTransparent: !opts.Opaque,
		SkipTaskbar:       true,
	}
	if err := ebiten.RunGameWithOptions(game, op); err != nil {
		if errors.Is(err, ebiten.Termination) {
			return nil
		}
		if opts.Opaque || !isGraphicsInitError(err) {
			return fmt.Errorf("run angel pet: %w", err)
		}
		log.Printf("transparent window unavailable, relaunching in opaque mode: %v", err)
		self, selfErr := os.Executable()
		if selfErr != nil {
			return fmt.Errorf("run angel pet: %w", err)
		}
		cmd := exec.Command(self, append(os.Args[1:], "-opaque")...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if startErr := cmd.Start(); startErr != nil {
			return fmt.Errorf("run angel pet: %w (opaque relaunch failed: %v)", err, startErr)
		}
		return nil
	}
	return nil
}

// isGraphicsInitError reports whether a RunGame failure comes from window or
// graphics initialization, in which case an opaque retry is meaningful. Other
// failures, such as host resource exhaustion, are returned unchanged.
func isGraphicsInitError(err error) bool {
	msg := strings.ToLower(err.Error())
	for _, hint := range []string{"glfw", "opengl", "directx", "graphics", "transparent", "metal", "vulkan"} {
		if strings.Contains(msg, hint) {
			return true
		}
	}
	return false
}

var panelURL string

const version = "0.3.0"

func main() {
	// Fatal startup errors are invisible when the binary is launched without a
	// console, so mirror the log into the user cache directory on every platform.
	if cacheDir, err := os.UserCacheDir(); err == nil {
		logDir := filepath.Join(cacheDir, "vy-eangel")
		if err := os.MkdirAll(logDir, 0o755); err == nil {
			if f, err := os.OpenFile(filepath.Join(logDir, "vy-eangel.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
				defer f.Close()
				log.SetOutput(io.MultiWriter(os.Stderr, f))
			}
		}
	}
	log.Printf("vy-eangel starting")
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
