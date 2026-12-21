//go:build windows

package tray

func iconBytes() []byte {
	// The Windows notification area requires the ICO container format; raw PNG
	// bytes are rejected by fyne/systray with a misleading success-like error.
	return pngToICO(IconPNG(), 32, 32)
}
