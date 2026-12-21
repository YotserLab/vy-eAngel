package tray

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"sync"
)

const (
	MessageDownloadURL = ""
	DownloadTitle      = "Baixar mensagens do servidor"
	ExitTitle          = "Sair"
	TestAlertTitle     = "Testar alerta"
)

type MenuItem interface {
	Clicked() <-chan struct{}
	Disable()
	Enable()
	Disabled() bool
}

type Controller struct {
	requestExit     func()
	download        func()
	downloadEnabled bool

	mu           sync.Mutex
	downloadItem MenuItem
	exitItem     MenuItem
	stopCh       chan struct{}
	started      bool
	active       bool
}

func NewController(requestExit, download func(), downloadEnabled bool) *Controller {
	return &Controller{requestExit: requestExit, download: download, downloadEnabled: downloadEnabled}
}

func (c *Controller) MenuLabels() []string {
	// DSK-R09
	return []string{DownloadTitle, ExitTitle}
}

func (c *Controller) Attach(downloadItem, exitItem MenuItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.downloadItem = downloadItem
	c.exitItem = exitItem
	// DSK-R10
	if c.downloadEnabled {
		downloadItem.Enable()
	} else {
		downloadItem.Disable()
	}
}

func (c *Controller) Start() {
	c.mu.Lock()
	if c.started || c.downloadItem == nil || c.exitItem == nil {
		c.mu.Unlock()
		return
	}
	c.started = true
	c.active = true
	c.stopCh = make(chan struct{})
	stopCh := c.stopCh
	c.mu.Unlock()

	go c.loop(stopCh)
}

func (c *Controller) loop(stopCh <-chan struct{}) {
	for {
		select {
		case <-c.downloadItem.Clicked():
			// DSK-R10
			if c.downloadEnabled && c.download != nil {
				c.download()
			}
		case <-c.exitItem.Clicked():
			// DSK-R11
			if c.requestExit != nil {
				c.requestExit()
			}
		case <-stopCh:
			return
		}
	}
}

func (c *Controller) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return
	}
	close(c.stopCh)
	c.started = false
	c.active = false
}

func (c *Controller) Active() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.active
}

func fillCircle(img *image.RGBA, cx, cy, radius float64, fill color.RGBA) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			if dx*dx+dy*dy <= radius*radius {
				img.SetRGBA(x, y, fill)
			}
		}
	}
}

func IconPNG() []byte {
	// DSK-R08
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	gold := color.RGBA{R: 255, G: 218, B: 92, A: 255}
	skin := color.RGBA{R: 255, G: 226, B: 204, A: 255}
	robe := color.RGBA{R: 248, G: 252, B: 255, A: 255}
	for x := 8; x < 24; x++ {
		for y := 3; y < 7; y++ {
			img.SetRGBA(x, y, gold)
		}
	}
	fillCircle(img, 16, 13, 7, skin)
	for y := 18; y < 29; y++ {
		halfWidth := 3 + (y-18)/2
		for x := 16 - halfWidth; x <= 16+halfWidth; x++ {
			if x >= 0 && x < 32 {
				img.SetRGBA(x, y, robe)
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil
	}
	return out.Bytes()
}

type SettingsAction int

const (
	ActionToggleAlerts SettingsAction = iota
	ActionThreshold30
	ActionThreshold60
	ActionThreshold120
	ActionFrequencySparse
	ActionFrequencyNormal
	ActionFrequencyFrequent
	ActionTestAlert
	ActionCopyReference
)

var SettingLabels = map[SettingsAction]string{
	ActionToggleAlerts: "Ativar/desativar alertas", ActionThreshold30: "Ocioso 30s", ActionThreshold60: "Ocioso 60s", ActionThreshold120: "Ocioso 120s", ActionFrequencySparse: "Recorrência rara", ActionFrequencyNormal: "Recorrência normal", ActionFrequencyFrequent: "Recorrência frequente", ActionTestAlert: TestAlertTitle, ActionCopyReference: "Copiar referência",
}

func (c *Controller) AttachSettings(items map[SettingsAction]MenuItem, callback func(SettingsAction)) {
	// INT-R02
	for action, item := range items {
		go func(a SettingsAction, it MenuItem) {
			for range it.Clicked() {
				if callback != nil {
					callback(a)
				}
			}
		}(action, item)
	}
}

type CopyRunner func(string) error

func CopyReference(reference string, runner CopyRunner) error {
	// ALT-R06
	if reference == "" || runner == nil {
		return fmt.Errorf("no visible alert reference")
	}
	return runner(reference)
}

// pngToICO wraps PNG image data in a minimal ICO container, which the Windows
// shell requires for notification-area icons. ICO supports embedded PNG payload
// directly, so no re-encoding is needed.
func pngToICO(pngData []byte, width, height int) []byte {
	if len(pngData) == 0 {
		return nil
	}
	out := make([]byte, 0, 22+len(pngData))
	// ICONDIR: reserved=0, type=1 (icon), count=1
	out = append(out, 0, 0, 1, 0, 1, 0)
	// ICONDIRENTRY
	w, h := byte(width), byte(height)
	if width >= 256 {
		w = 0
	}
	if height >= 256 {
		h = 0
	}
	out = append(out, w, h, 0, 0) // width, height, palette colors, reserved
	out = append(out, 1, 0)       // color planes
	out = append(out, 32, 0)      // bits per pixel
	size := uint32(len(pngData))
	out = append(out, byte(size), byte(size>>8), byte(size>>16), byte(size>>24))
	out = append(out, 22, 0, 0, 0) // image data offset = 6 + 16
	out = append(out, pngData...)
	return out
}
