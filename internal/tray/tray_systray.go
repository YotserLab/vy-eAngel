//go:build linux || windows

package tray

import "fyne.io/systray"

type systrayMenuItem struct {
	item *systray.MenuItem
}

func (i systrayMenuItem) Clicked() <-chan struct{} { return i.item.ClickedCh }
func (i systrayMenuItem) Disable()                 { i.item.Disable() }
func (i systrayMenuItem) Enable()                  { i.item.Enable() }
func (i systrayMenuItem) Disabled() bool           { return i.item.Disabled() }

type Handle struct {
	controller *Controller
	end        func()
}

func (h *Handle) Close() {
	if h == nil {
		return
	}
	h.controller.Stop()
	if h.end != nil {
		defer func() {
			// DSK-R08
			_ = recover()
		}()
		h.end()
	}
}

func StartPlatform(requestExit, download func(), downloadEnabled bool, settingsCallbacks ...func(SettingsAction)) (*Handle, error) {
	controller := NewController(requestExit, download, downloadEnabled)
	start, end := systray.RunWithExternalLoop(func() {
		// DSK-R08
		systray.SetIcon(iconBytes())
		systray.SetTooltip("vy-eAngel")
		downloadItem := systray.AddMenuItem(DownloadTitle, DownloadTitle)
		exitItem := systray.AddMenuItem(ExitTitle, ExitTitle)
		// DSK-R09
		controller.Attach(systrayMenuItem{item: downloadItem}, systrayMenuItem{item: exitItem})
		if len(settingsCallbacks) > 0 && settingsCallbacks[0] != nil {
			// INT-R02
			items := map[SettingsAction]MenuItem{}
			for action, label := range SettingLabels {
				items[action] = systrayMenuItem{item: systray.AddMenuItem(label, label)}
			}
			controller.AttachSettings(items, settingsCallbacks[0])
		}
		controller.Start()
	}, nil)
	// DSK-R08
	start()
	return &Handle{controller: controller, end: end}, nil
}
