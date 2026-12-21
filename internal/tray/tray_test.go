package tray

import (
	"bytes"
	"testing"
	"time"
)

type fakeMenuItem struct {
	clicks   chan struct{}
	disabled bool
}

func newFakeMenuItem() *fakeMenuItem {
	return &fakeMenuItem{clicks: make(chan struct{}, 1)}
}

func (i *fakeMenuItem) Clicked() <-chan struct{} { return i.clicks }
func (i *fakeMenuItem) Disable()                 { i.disabled = true }
func (i *fakeMenuItem) Enable()                  { i.disabled = false }
func (i *fakeMenuItem) Disabled() bool           { return i.disabled }

func waitForCall(t *testing.T, calls <-chan int, want int) {
	t.Helper()
	select {
	case got := <-calls:
		if got != want {
			t.Fatalf("callback call count = %d, want %d", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for callback")
	}
}

func Test_DSK_R09TrayMenuHasExactlyDownloadAndExitLabels(t *testing.T) {
	if DownloadTitle != "Baixar mensagens do servidor" {
		t.Fatalf("download title = %q", DownloadTitle)
	}
	if ExitTitle != "Sair" {
		t.Fatalf("exit title = %q", ExitTitle)
	}
	controller := NewController(func() {}, func() {}, false)
	if len(controller.MenuLabels()) != 2 {
		t.Fatalf("menu labels = %#v, want exactly two", controller.MenuLabels())
	}
}

func Test_DSK_R10EmptyURLKeepsDownloadVisibleDisabledAndOffline(t *testing.T) {
	calls := make(chan int, 1)
	controller := NewController(func() {}, func() { calls <- 1 }, false)
	download := newFakeMenuItem()
	exit := newFakeMenuItem()
	controller.Attach(download, exit)
	controller.Start()
	defer controller.Stop()

	if !download.Disabled() {
		t.Fatal("download item is enabled while the fixed URL is empty")
	}
	download.clicks <- struct{}{}
	select {
	case <-calls:
		t.Fatal("disabled download item performed a network request callback")
	case <-time.After(30 * time.Millisecond):
	}
}

func Test_DSK_R11SelectingExitRequestsApplicationTermination(t *testing.T) {
	calls := make(chan int, 1)
	requested := 0
	controller := NewController(func() { requested++; calls <- requested }, func() {}, false)
	controller.Attach(newFakeMenuItem(), newFakeMenuItem())
	controller.Start()
	defer controller.Stop()

	controller.exitItem.(*fakeMenuItem).clicks <- struct{}{}
	waitForCall(t, calls, 1)
}

func Test_DSK_R08TrayIconIsEmbeddedPNG(t *testing.T) {
	icon := IconPNG()
	if len(icon) == 0 || !bytes.HasPrefix(icon, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatal("tray icon is not embedded PNG data")
	}
}

func Test_DSK_R14MissingBackendLeavesControllerInactive(t *testing.T) {
	controller := NewController(func() {}, func() {}, false)
	if controller.Active() {
		t.Fatal("controller active before attaching a backend menu")
	}
	controller.Start()
	if controller.Active() {
		t.Fatal("controller active without tray backend items")
	}
}

func Test_INT_R02SettingsExposeRequiredControls(t *testing.T) {
	for _, a := range []SettingsAction{ActionToggleAlerts, ActionThreshold30, ActionThreshold60, ActionThreshold120, ActionFrequencySparse, ActionFrequencyNormal, ActionFrequencyFrequent, ActionTestAlert} {
		if SettingLabels[a] == "" {
			t.Fatalf("missing label %v", a)
		}
	}
}
func Test_INT_R03TestAlertActionInvokesCallback(t *testing.T) {
	calls := make(chan SettingsAction, 1)
	c := NewController(func() {}, func() {}, false)
	item := newFakeMenuItem()
	c.AttachSettings(map[SettingsAction]MenuItem{ActionTestAlert: item}, func(a SettingsAction) { calls <- a })
	item.clicks <- struct{}{}
	select {
	case got := <-calls:
		if got != ActionTestAlert {
			t.Fatalf("action=%v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func Test_ALT_R06CopyReferenceUsesVisibleReference(t *testing.T) {
	got := ""
	if err := CopyReference("Apocalipse 3:2", func(v string) error { got = v; return nil }); err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("reference not copied")
	}
	if err := CopyReference("", func(v string) error { return nil }); err == nil {
		t.Fatal("empty reference accepted")
	}
}

func TestPNGToICOWrapsPNGWithValidHeader(t *testing.T) {
	pngData := IconPNG()
	ico := pngToICO(pngData, 32, 32)
	if len(ico) != 22+len(pngData) {
		t.Fatalf("ico length = %d, want %d", len(ico), 22+len(pngData))
	}
	if ico[0] != 0 || ico[1] != 0 || ico[2] != 1 || ico[4] != 1 {
		t.Fatalf("invalid ICONDIR header: %v", ico[:6])
	}
	if ico[6] != 32 || ico[7] != 32 {
		t.Fatalf("invalid dimensions in entry: %dx%d", ico[6], ico[7])
	}
	if ico[22] != 0x89 || ico[23] != 'P' {
		t.Fatal("embedded payload is not the original PNG")
	}
	if got := pngToICO(nil, 32, 32); got != nil {
		t.Fatal("empty png input must produce nil output")
	}
}
