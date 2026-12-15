package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/yotserlab/vy-eangel/internal/pet"
)

func run() error {
	const fallbackScreenW, fallbackScreenH = 800, 600
	game, err := pet.NewGame(fallbackScreenW, fallbackScreenH, rand.New(rand.NewSource(time.Now().UnixNano())))
	if err != nil {
		return fmt.Errorf("create angel pet: %w", err)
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
