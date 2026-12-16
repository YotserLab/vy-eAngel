package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/yotserlab/vy-eangel/internal/desktop"
	"github.com/yotserlab/vy-eangel/internal/messages"
	"github.com/yotserlab/vy-eangel/internal/pet"
	"github.com/yotserlab/vy-eangel/internal/tray"
)

func run() error {
	const fallbackScreenW, fallbackScreenH = 800, 600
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
	downloadMessages := func() {
		// DSK-R12b
		if syncer != nil {
			go func() {
				_ = syncer.Download()
			}()
		}
	}

	// DSK-R08
	// DSK-R10
	trayHandle, err := tray.StartPlatform(requestExit, downloadMessages, tray.MessageDownloadURL != "")
	if err == nil && trayHandle != nil {
		defer trayHandle.Close()
	}

	// DSK-R02b
	if idleSource, err := desktop.NewPlatformIdleSource(); err == nil && librarySet != nil {
		poller := desktop.NewIdlePoller(idleSource, time.Now)
		scheduler := desktop.NewAlertScheduler(rng, time.Now)
		game.SetAlertController(desktop.NewAlertController(poller, scheduler, librarySet))
	}

	ebiten.SetWindowSize(pet.WindowWidth, pet.WindowHeight)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)

	op := &ebiten.RunGameOptions{
		ScreenTransparent: true,
		SkipTaskbar:       true,
	}
	if err := ebiten.RunGameWithOptions(game, op); err != nil && !errors.Is(err, ebiten.Termination) {
		return fmt.Errorf("run angel pet: %w", err)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
