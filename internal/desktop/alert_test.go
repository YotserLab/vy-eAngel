package desktop

import (
	"strings"
	"testing"
	"time"

	"github.com/yotserlab/vy-eangel/internal/messages"
)

type alertRandom struct {
	messageIndex  int
	intervalIndex int
}

func (r alertRandom) Intn(n int) int {
	// DSK-R03
	if n == 181 {
		return r.intervalIndex
	}
	return r.messageIndex % n
}

func alertTestLibrary() messages.Library {
	return messages.Library{
		Version: 1,
		Messages: []messages.Message{
			{ID: "one", Text: "primeira", Reference: "Apocalipse 1:1"},
			{ID: "two", Text: "segunda", Reference: "Apocalipse 2:1"},
		},
	}
}

func Test_DSK_R03ShowsRandomMessageAtIdleThreshold(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	scheduler := NewAlertScheduler(alertRandom{messageIndex: 1}, func() time.Time { return nowValue })
	state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 59999}, alertTestLibrary())
	if state.Visible {
		t.Fatal("alert visible before the 60 second threshold")
	}

	state = scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, alertTestLibrary())
	if !state.Visible {
		t.Fatal("alert not visible at the 60 second threshold")
	}
	if state.Message.ID != "two" {
		t.Fatalf("message id = %q, want randomly selected %q", state.Message.ID, "two")
	}
}

func Test_DSK_R04AlertHidesAfterTwelveSeconds(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	library := alertTestLibrary()
	scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, library)

	nowValue = nowValue.Add(12*time.Second - time.Millisecond)
	if state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 70000}, library); !state.Visible {
		t.Fatal("alert hidden before twelve seconds elapsed")
	}
	nowValue = nowValue.Add(time.Millisecond)
	if state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 70000}, library); state.Visible {
		t.Fatal("alert still visible after twelve seconds")
	}
}

func Test_DSK_R05NextAlertUsesRandomIntervalBetween120And300Seconds(t *testing.T) {
	for _, tc := range []struct {
		name     string
		interval int
	}{
		{name: "minimum", interval: 0},
		{name: "maximum", interval: 180},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nowValue := time.Unix(1000, 0)
			scheduler := NewAlertScheduler(alertRandom{intervalIndex: tc.interval}, func() time.Time { return nowValue })
			library := alertTestLibrary()
			scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, library)
			nowValue = nowValue.Add(12 * time.Second)
			scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 72000}, library)

			wait := time.Duration(120+tc.interval) * time.Second
			nowValue = nowValue.Add(wait - time.Millisecond)
			if state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 90000}, library); state.Visible {
				t.Fatalf("alert visible before %v recurrence interval", wait)
			}
			nowValue = nowValue.Add(time.Millisecond)
			if state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 90000}, library); !state.Visible {
				t.Fatalf("alert not visible after %v recurrence interval", wait)
			}
		})
	}
}

func Test_DSK_R06ActivityHidesAndResetsAlertScheduler(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	library := alertTestLibrary()
	scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, library)

	nowValue = nowValue.Add(5 * time.Second)
	if state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 1000}, library); state.Visible {
		t.Fatal("alert remained visible after user activity")
	}
	nowValue = nowValue.Add(10 * time.Second)
	if state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 59000}, library); state.Visible {
		t.Fatal("alert visible while user remained below idle threshold")
	}
	nowValue = nowValue.Add(time.Second)
	if state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, library); !state.Visible {
		t.Fatal("alert did not restart when the user became idle again")
	}
}

func Test_DSK_R02bUnavailableIdleProviderHidesAlert(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	library := alertTestLibrary()
	scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, library)
	if state := scheduler.Update(IdleStatus{Available: false}, library); state.Visible {
		t.Fatal("alert remained visible when idle monitoring became unavailable")
	}
}

func Test_ALT_R04MultiPageAlertAdvancesAndPreservesReference(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	long := strings.Repeat("a", 330)
	library := messages.Library{Version: 1, Messages: []messages.Message{{ID: "long", Text: long, Reference: "Apocalipse 3:2"}}}
	scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, library)
	nowValue = nowValue.Add(4 * time.Second)
	state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 64000}, library)
	if state.PageIndex != 1 || state.Message.Reference != "Apocalipse 3:2" || len([]rune(state.PageText)) != 160 {
		t.Fatalf("page=%d reference=%q len=%d", state.PageIndex, state.Message.Reference, len([]rune(state.PageText)))
	}
}

func Test_ALT_R02ThemeFilterSelectsEligibleMessages(t *testing.T) {
	l := messages.Library{Version: 1, Messages: []messages.Message{{ID: "a", Reference: "Apocalipse 1:1"}, {ID: "b", Reference: "Lucas 1:1", Theme: "hope"}}}
	if len(FilterLibrary(l, "revelation").Messages) != 1 {
		t.Fatal("revelation filter failed")
	}
	if FilterLibrary(l, "hope").Messages[0].ID != "b" {
		t.Fatal("theme filter failed")
	}
}
func Test_ALT_R05QuietHoursIncludingMidnight(t *testing.T) {
	if !QuietHoursActive(true, "22:00", "07:00", time.Date(2026, 1, 1, 23, 0, 0, 0, time.Local)) {
		t.Fatal("quiet hours inactive at night")
	}
	if QuietHoursActive(true, "22:00", "07:00", time.Date(2026, 1, 1, 12, 0, 0, 0, time.Local)) {
		t.Fatal("quiet hours active at noon")
	}
}

func Test_INT_R03PreviewShowsAlertWithoutIdleThreshold(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	settings := NewAlertSettings()
	settings.SetEnabled(false)
	scheduler.SetSettings(settings)
	settings.RequestPreview()
	state := scheduler.Update(IdleStatus{Available: false}, alertTestLibrary())
	if !state.Visible {
		t.Fatal("preview alert not visible")
	}
	nowValue = nowValue.Add(time.Second)
	state = scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 0}, alertTestLibrary())
	if !state.Visible {
		t.Fatal("preview alert hidden by user activity before its visible duration")
	}
}

func Test_MNU_R05bPauseSuppressesAlertsWhileMonitoring(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	settings := NewAlertSettings()
	// MNU-R05a: bounded pause with automatic expiry.
	settings.PauseFor(30*time.Minute, nowValue)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	scheduler.SetSettings(settings)

	state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, alertTestLibrary())
	if state.Visible {
		t.Fatal("alert visible during pause")
	}
	nowValue = nowValue.Add(5 * time.Minute)
	state = scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 300000}, alertTestLibrary())
	if state.Visible {
		t.Fatal("alert still visible mid-pause")
	}
	if !settings.Paused(nowValue) {
		t.Fatal("pause should still be active")
	}
}

func Test_MNU_R05PauseExistsAsMenuDrivenControl(t *testing.T) {
	// MNU-R05: the pause is a settings-level control with bounded duration.
	nowValue := time.Unix(1000, 0)
	settings := NewAlertSettings()
	if settings.Paused(nowValue) {
		t.Fatal("settings should not start paused")
	}
	settings.PauseFor(30*time.Minute, nowValue)
	if !settings.Paused(nowValue.Add(time.Minute)) {
		t.Fatal("pause not active after PauseFor")
	}
}

func Test_MNU_R05cPauseExpiryResumesAsActivityReturn(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	settings := NewAlertSettings()
	settings.PauseFor(30*time.Minute, nowValue)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	scheduler.SetSettings(settings)
	scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, alertTestLibrary())

	// MNU-R05a/R05c: after the pause expires the schedule behaves as if the
	// user had just returned from activity — an idle user gets the next alert.
	nowValue = nowValue.Add(31 * time.Minute)
	if settings.Paused(nowValue) {
		t.Fatal("pause should have expired automatically")
	}
	state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 60000}, alertTestLibrary())
	if !state.Visible {
		t.Fatal("alerts should resume after pause expiry for an idle user")
	}
}

func Test_MNU_R04MenuTestAlertImmediateRegardlessOfIdle(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	settings := NewAlertSettings()
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	scheduler.SetSettings(settings)
	settings.RequestPreview()
	// zero idle milliseconds — the alert must still fire immediately.
	state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 0}, alertTestLibrary())
	if !state.Visible {
		t.Fatal("menu test alert should appear immediately regardless of idle time")
	}
}

func Test_POM_R03CompletionAlertShowsCustomMessageNotVerse(t *testing.T) {
	nowValue := time.Unix(1000, 0)
	scheduler := NewAlertScheduler(alertRandom{}, func() time.Time { return nowValue })
	scheduler.ShowCompletion("Fim do foco — hora da pausa.")
	state := scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 0}, alertTestLibrary())
	if !state.Visible {
		t.Fatal("completion alert should be visible regardless of idle time")
	}
	if state.Message.Text != "Fim do foco — hora da pausa." {
		t.Fatalf("message = %q, want completion text", state.Message.Text)
	}
	if state.Message.Reference != "" {
		t.Fatal("completion alerts carry no biblical reference")
	}
	// standard visibility duration applies (DSK-R04 path)
	nowValue = nowValue.Add(AlertVisibleDuration + time.Second)
	state = scheduler.Update(IdleStatus{Available: true, IdleMilliseconds: 0}, alertTestLibrary())
	if state.Visible {
		t.Fatal("completion alert should hide after the standard duration")
	}
}
