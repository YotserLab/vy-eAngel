package pet

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

// POM-R01/R05/R06: session kinds — pomodoro focus, pomodoro break,
// standalone countdown timer and count-up stopwatch.
type FocusKind int

const (
	FocusNone FocusKind = iota
	FocusPomodoro
	FocusBreak
	FocusTimer
	FocusStopwatch
)

const focusTicksPerSecond = 60

func (k FocusKind) Label() string {
	switch k {
	case FocusPomodoro:
		return "pomodoro"
	case FocusBreak:
		return "pausa"
	case FocusTimer:
		return "timer"
	case FocusStopwatch:
		return "cronometro"
	}
	return ""
}

// FocusSession is the single active focus session (POM-R07).
type FocusSession struct {
	Kind            FocusKind
	paused          bool
	remainingTicks  int
	elapsedTicks    int
	finishedPending bool
}

// FocusController owns the active session and the pomodoro cycle count.
type FocusController struct {
	session *FocusSession
	// POM-R04a
	cyclesCompleted int
}

func NewFocusController() *FocusController { return &FocusController{} }

// POM-R04: cycle tracking lives in the controller, not the session.
// POM-R04b: every fourth completed focus countdown earns the long break.
func (c *FocusController) SuggestedBreakMinutes(breakMinutes, longBreakMinutes int) int {
	if c.cyclesCompleted > 0 && c.cyclesCompleted%4 == 0 {
		return longBreakMinutes
	}
	return breakMinutes
}

// POM-R03: completion text per session kind — never a biblical verse.
func CompletionText(kind FocusKind) string {
	switch kind {
	case FocusPomodoro:
		return "Fim do foco — hora da pausa."
	case FocusBreak:
		return "Fim da pausa — pronto para focar?"
	case FocusTimer:
		return "Tempo encerrado."
	}
	return ""
}

// POM-R07: starting any session silently ends the previous one.
func (c *FocusController) start(kind FocusKind, minutes int) {
	c.session = &FocusSession{Kind: kind}
	if minutes > 0 {
		c.session.remainingTicks = minutes * 60 * focusTicksPerSecond
	}
}

// POM-R01
func (c *FocusController) StartPomodoro(focusMinutes int) { c.start(FocusPomodoro, focusMinutes) }

// POM-R04c: breaks are started explicitly by the user through the
// menu, never automatically — after a break ends the session simply idles
// until the user chooses the next focus or stops.
func (c *FocusController) StartBreak(minutes int) { c.start(FocusBreak, minutes) }

// POM-R05
func (c *FocusController) StartTimer(minutes int) { c.start(FocusTimer, minutes) }

// POM-R06
func (c *FocusController) StartStopwatch() { c.start(FocusStopwatch, 0) }

func (c *FocusController) Stop() { c.session = nil }

func (c *FocusController) Active() bool { return c.session != nil }

func (c *FocusController) Kind() FocusKind {
	if c.session == nil {
		return FocusNone
	}
	return c.session.Kind
}

func (c *FocusController) Paused() bool {
	return c.session != nil && c.session.paused
}

func (c *FocusController) CyclesCompleted() int { return c.cyclesCompleted }

// POM-R02b: clicking the plaque toggles pause and resume.
func (c *FocusController) TogglePause() {
	if c.session != nil {
		c.session.paused = !c.session.paused
	}
}

// Tick advances the session by one game update. It returns true exactly
// once when a countdown finishes (POM-R03 consumes this edge).
func (c *FocusController) Tick() bool {
	s := c.session
	if s == nil || s.paused {
		return false
	}
	if s.Kind == FocusStopwatch {
		s.elapsedTicks++
		return false
	}
	if s.remainingTicks > 0 {
		s.remainingTicks--
		if s.remainingTicks == 0 {
			if s.Kind == FocusPomodoro {
				// POM-R04a
				c.cyclesCompleted++
			}
			return true
		}
	}
	return false
}

// Display renders mm:ss — countdowns show remaining time (POM-R02a),
// the stopwatch shows elapsed time (POM-R06).
func (c *FocusController) Display() string {
	s := c.session
	if s == nil {
		return ""
	}
	ticks := s.remainingTicks
	if s.Kind == FocusStopwatch {
		ticks = s.elapsedTicks
	}
	totalSeconds := (ticks + focusTicksPerSecond - 1) / focusTicksPerSecond
	if s.Kind == FocusStopwatch {
		totalSeconds = ticks / focusTicksPerSecond
	}
	return fmt.Sprintf("%02d:%02d", totalSeconds/60, totalSeconds%60)
}

// POM-R02: the plaque is the session's only persistent visual element.
// POM-R09: sessions live only in memory — nothing is written to disk, so
// quitting the application discards any active session.
// Plaque geometry inside the normal canvas (POM-R02a/POM-R02c).
const (
	plaqueX      = 6.0
	plaqueY      = 92.0
	plaqueWidth  = 84.0
	plaqueHeight = 18.0
)

func PlaqueContains(x, y int) bool {
	fx, fy := float64(x), float64(y)
	return fx >= plaqueX && fx <= plaqueX+plaqueWidth && fy >= plaqueY && fy <= plaqueY+plaqueHeight
}

// DrawPlaque renders the countdown plaque procedurally (POM-R02a).
func DrawPlaque(dst *ebiten.Image, display string, paused bool) {
	bg := color.RGBA{R: 20, G: 26, B: 44, A: 220}
	border := color.RGBA{R: 255, G: 218, B: 92, A: 255}
	fg := color.RGBA{R: 238, G: 242, B: 252, A: 255}
	if paused {
		border = color.RGBA{R: 140, G: 150, B: 170, A: 255}
	}
	vector.DrawFilledRect(dst, plaqueX, plaqueY, plaqueWidth, plaqueHeight, bg, false)
	vector.StrokeRect(dst, plaqueX+0.5, plaqueY+0.5, plaqueWidth-1, plaqueHeight-1, 1, border, false)

	face := alertTextFace(11)
	op := &text.DrawOptions{}
	op.GeoM.Translate(plaqueX+plaqueWidth/2, plaqueY+3.5)
	op.ColorScale.ScaleWithColor(fg)
	op.PrimaryAlign = text.AlignCenter
	text.Draw(dst, display, face, op)
}
