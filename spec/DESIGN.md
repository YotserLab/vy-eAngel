# Design (generated; do not edit)

> Angel companion for Linux desktop and browser users who want a lightweight original chibi pet with vigilance alerts and accessible page reading.  (size L)

## Architecture

**Stack:**

- **language**: Go 1.27 toolchain with module target Go 1.25
- **graphics**: Ebitengine v2.10.7 vector and text rendering
- **desktop-linux**: fyne.io/systray v1.12.2 and github.com/godbus/dbus/v5 v5.2.4
- **tests**: Go standard testing package and net/http/httptest
- **build**: go test, go vet and go build
- **browser-extension**: strict TypeScript, Canvas 2D, WebExtensions Manifest V3, @mozilla/readability and browser speechSynthesis
- **browser-tests**: Vitest with mocked WebExtension, DOM, fetch and speechSynthesis APIs

**Structure:**

- `main.go`
- `go.mod`
- `go.sum`
- `internal/pet/model.go`
- `internal/pet/model_test.go`
- `internal/pet/render.go`
- `internal/pet/render_test.go`
- `internal/pet/game.go`
- `internal/pet/game_test.go`
- `internal/desktop/idle.go`
- `internal/desktop/idle_test.go`
- `internal/desktop/idle_mutter_linux.go`
- `internal/desktop/idle_stub.go`
- `internal/desktop/alert.go`
- `internal/desktop/alert_test.go`
- `internal/messages/messages.go`
- `internal/messages/messages.json`
- `internal/messages/messages_test.go`
- `internal/messages/sync.go`
- `internal/messages/sync_test.go`
- `internal/messages/cache.go`
- `internal/messages/cache_test.go`
- `internal/tray/tray.go`
- `internal/tray/tray_linux.go`
- `internal/tray/tray_stub.go`
- `internal/tray/tray_test.go`
- `internal/config/config.go`
- `internal/audio/audio.go`
- `internal/window/perch.go`
- `packaging/vy-eangel.desktop`
- `webextension/package.json`
- `webextension/tsconfig.json`
- `webextension/src/content/overlay.ts`
- `webextension/src/content/extract.ts`
- `webextension/src/background/index.ts`
- `webextension/src/popup/index.ts`
- `webextension/src/options/index.ts`

**External systems:**

- window-compositor
- gnome-mutter-idle-monitor
- status-notifier-host
- public-message-server
- gemini-api
- groq-api
- openrouter-api
- deepseek-api
- openai-api
- mistral-api
- custom-openai-compatible-api

## Decisions

### D01: Use Ebitengine v2.10.7 for windowing, rendering and input

**Because:** portable desktop graphics with transparent undecorated windows; latest stable dependency available

**Rejected:** direct X11/xgb or compositor-specific Wayland layer-shell in v1

**Accepted loss:** window positioning and always-on-top are best-effort on Wayland

**Revisit when:** real interaction with third-party windows becomes in scope

- **D02**: Keep pet behavior in a pure state machine independent from Ebiten so rules can be tested deterministically and future compositor backends can reuse it.
- **D03**: Render the approved chibi angel procedurally with Ebitengine vector primitives and an embedded Go font instead of external sprite, image or font files.
- **D04**: Treat window positioning, resizing, floating and drag movement as best-effort compositor operations rather than hard failure conditions.
- **D05**: Use injectable random sources, clocks and explicit tick advancement in pure logic for deterministic tests.
- **D06**: Read Linux idle time only from GNOME/Mutter IdleMonitor over session D-Bus, without capturing keystrokes, mouse movement, window contents or input events.
- **D07**: Keep the alert scheduler independent from the movement state machine so biblical alerts overlay normal pet behavior without adding movement states.
- **D08**: Use the normal and alert canvas dimensions defined by PET-R10 and request the larger canvas only while an alert is visible, reducing the transparent click interception area.
### D09: Use fyne.io/systray v1.12.2 with RunWithExternalLoop for Linux tray integration

**Because:** it supports the host StatusNotifier D-Bus interface without GTK and can coexist with the Ebitengine loop; CGO is already required by the desktop graphics stack

**Rejected:** GTK AppIndicator integration or a hand-written StatusNotifier D-Bus implementation

**Accepted loss:** tray behavior is validated only on Linux in this increment

**Revisit when:** Windows or macOS tray backends enter scope

- **D10**: Keep the fixed public message URL as an explicit empty constant until it is defined; the download menu item remains visible but disabled and performs no network request.
- **D11**: Use versioned JSON message libraries with local cache fallback so invalid or unreachable downloads never destroy the working embedded library.
- **D12**: Reimplement the browser companion in strict TypeScript with Canvas 2D instead of embedding the Go/Ebitengine renderer, because content-script isolation and browser packaging are simpler and safer.
- **D13**: Use @mozilla/readability article extraction bundled with the extension so page processing works without a remote extraction service.
- **D14**: Send AI requests only from the background service worker; content scripts provide extracted article text and never receive provider keys.
- **D15**: Use browser speechSynthesis as the only narration backend in this increment and explicitly reject edge-tts or a self-hosted TTS proxy.
- **D16**: Isolate each AI provider behind a narrow mockable HTTPS adapter using explicit endpoint, model, timeout and response validation rather than provider SDKs.
- **D17**: Require an explicit local-or-sync storage choice before saving an API key; neither storage location is silently selected.
- **D18**: Request broad http/https host access because the user chose automatic page processing, while excluding restricted schemes and exposing per-origin disable controls.
- **D19**: Revisit D15 because natural neural voices are unavailable in Chrome speechSynthesis — optional external TTS is supported through narrow HTTPS adapters in the background worker, keeping browser speechSynthesis as default and fallback.
- **D20**: Transfer external TTS audio to content scripts as base64 data URLs in extension messages rather than fetching remote audio from page context, keeping keys and endpoints inside the background worker.

## Data Model

### ContextMenu

Fields: open: whether the in-window menu is visible, focused_index: keyboard-highlighted item index, items: ordered action labels and identifiers

### PauseState

Fields: active: whether alert vigilance is paused, expires_at: tick or timestamp when the pause ends automatically

### ExternalTtsConfig

Fields: provider_kind: openai-speech or azure-speech adapter selector, endpoint: HTTPS URL for OpenAI-compatible speech endpoints, region: Azure Speech region for official subscriptions, voice: neural voice name such as pt-BR-FranciscaNeural, key_storage: explicit browser local or sync storage choice, enabled: whether external narration replaces browser speechSynthesis, consented: explicit acknowledgement that narration text is sent to the service

### ExternalAudio

Fields: mime_type: audio mime type returned by the provider, base64_data: audio bytes encoded for extension message transfer, duration: playback duration in seconds when known

### Pet

Fields: x: float64 horizontal window position in pixels, y: float64 vertical window position in pixels, vx: float64 horizontal velocity in pixels per update, vy: float64 vertical velocity in pixels per update squared integration, state: enum flying falling walking sleeping dragging, tick: integer monotonic behavior tick

### IdleStatus

Fields: available: boolean whether the OS idle backend can be queried, idle_milliseconds: uint64 milliseconds since the last user input reported by the OS

### Alert

Fields: state: enum hidden visible, message_id: string identifier of the active biblical message, visible_until: timestamp when the current alert should hide, next_at: timestamp when the next idle alert may appear

### Message

Fields: id: string unique stable message identifier, text: string user-visible warning text, reference: string biblical reference label

### TrayMenu

Fields: download_enabled: boolean whether manual synchronization can be selected, exit_requested: boolean set after the user selects the tray exit item

### MessageLibrary

Fields: source: enum embedded cache downloaded, version: integer schema version currently fixed to 1, messages: list of validated Message entries

### Reaction

Fields: trigger: enum click drag release, state: enum inactive active, started_tick: integer behavior tick

### CompanionAction

Fields: kind: enum sitting stretching observing gliding circling, started_tick: integer behavior tick, duration: integer duration in updates

### MessageTheme

Fields: id: canonical theme identifier, label: user-visible theme label

### AlertPage

Fields: message_id: source message identifier, page_index: zero-based page number, text: page text up to 160 characters

### QuietHours

Fields: enabled: boolean whether suppression is active, start: local time when quiet period begins, end: local time when quiet period ends

### AlertFilter

Fields: theme: selected canonical theme or all, translation_mode: paraphrase or reference-focused display mode

### AppConfig

Fields: alerts_enabled: boolean whether idle alerts are enabled, idle_threshold_ms: integer 30000 60000 or 120000, frequency: enum sparse normal frequent, quiet_hours: configured quiet period, theme_filter: selected alert filter, sound_enabled: boolean default false, monitor: selected monitor index

### AudioSettings

Fields: enabled: boolean default false, volume: number from 0 to 1

### MonitorSelection

Fields: index: selected monitor index, primary: fallback monitor indicator

### WindowPerch

Fields: window_id: platform window identifier, x: horizontal geometry, y: vertical geometry, width: window width in pixels

### Expression

Fields: state: enum neutral blinking surprised serious yawning, started_tick: integer behavior tick when expression started, duration: integer duration in updates

### BrowserPet

Fields: viewport_x: horizontal position inside the viewport in pixels, viewport_y: vertical position inside the viewport in pixels, state: enum hidden visible flying falling walking sleeping dragging, tick: integer monotonic browser behavior tick, visible: boolean whether the overlay is currently shown

### PageExtraction

Fields: url: canonical page URL used for idempotency, title: extracted article or page title, content_hash: stable hash of extracted text, text: readability-style article text without form or script content, extracted_at: timestamp of extraction

### Summary

Fields: mode: enum local ai, text: validated summary text, takeaways: list of validated takeaway strings, source_hash: hash of the source extraction

### TtsPlayback

Fields: state: enum idle speaking paused stopped, voice: selected browser speech voice identifier, rate: numeric speech rate, pitch: numeric speech pitch, volume: numeric volume from 0 to 1

### AiProviderConfig

Fields: provider: enum gemini groq openrouter deepseek openai mistral custom, model: provider model identifier, endpoint: HTTPS endpoint or preset identifier, key_storage: enum local sync, enabled: boolean whether automatic AI processing is active

### SitePreference

Fields: origin: normalized http or https origin, pet_enabled: boolean whether overlay injection is allowed, processing_enabled: boolean whether extraction and summarization are allowed


## Data Flows

### autonomous-flight

**Happy path:** tick -> model state update [PET-R01] -> screen boundary clamp [PET-R02] -> Ebiten render [PET-R09]

**on compositor refusal: continue animation [PET-R12]**

### drag-release

**Happy path:** mouse input -> dragging state [PET-R06] -> release transition [PET-R07] -> gravity and floor behavior [PET-R03]

### idle-alert

**Happy path:** D-Bus idle milliseconds [DSK-R01] -> cached once per second [DSK-R02a] -> scheduler [DSK-R03] -> vector trumpet balloon [PET-R15b]

### close

**Happy path:** right mouse input or tray Sair [DSK-R11] -> shared exit request [PET-R08] -> process termination

### message-sync

**Happy path:** tray download selection -> HTTPS GET [DSK-R12a] -> schema validation [DSK-R07] -> cache [DSK-R13]

**on failure: keep active library**

### browser-overlay-load

**Happy path:** normal http/https page -> content script [BRW-R04] -> shadow DOM canvas [BRW-R02] -> browser pet state machine [BRW-R03]

**on restricted or blocked origin: no overlay**

### local-page-reading

**Happy path:** readable DOM -> article extraction [BRW-R05] -> URL plus content hash idempotency [BRW-R06] -> deterministic local summary [BRW-R07] -> speechSynthesis [BRW-R08]

**on speech autoplay refusal: explicit listen action [BRW-R09]**

### ai-page-reading

**Happy path:** extracted article text [BRW-R13] -> background provider adapter [BRW-R14b] -> response validation [BRW-R14a] -> overlay summary and takeaways

**on failure: local summary fallback [BRW-R14c]**


## Interfaces

- `desktop-window`: transparent screen window -> PET-R01, PET-R02, PET-R06, PET-R08, PET-R09, PET-R12
- `autonomous-behavior`: state machine behavior -> PET-R03, PET-R04, PET-R05, PET-R07, PET-R13, PET-R14
- `vector-rendering`: procedural chibi scene graph -> PET-R10, PET-R11, PET-R15
- `idle-alerts`: Linux idle status -> alert scheduler -> biblical balloon -> DSK-R01, DSK-R02, DSK-R03, DSK-R04, DSK-R05, DSK-R06
- `message-library`: embedded or cached JSON messages -> validation -> active library -> DSK-R07
- `tray-menu`: Linux tray icon -> download disabled state and exit request -> DSK-R08, DSK-R09, DSK-R10, DSK-R11
- `message-sync`: manual HTTPS download -> validation -> cache -> active library -> DSK-R12, DSK-R13
- `companion-reactions`: cursor and mouse input -> deterministic expression/reaction overlay -> CMP-R01, CMP-R02, CMP-R03, CMP-R04, CMP-R07
- `alert-customization`: validated message themes and configuration -> filtered paginated alerts -> ALT-R01, ALT-R02, ALT-R03, ALT-R04, ALT-R05, ALT-R06
- `desktop-integration`: persistent config -> tray controls platform backends packaging and window interaction -> INT-R01, INT-R02, INT-R03, INT-R04, INT-R05, INT-R06, INT-R07, INT-R08, INT-R09, INT-R10, INT-R11
- `browser-overlay`: content script -> isolated shadow DOM Canvas 2D viewport overlay -> BRW-R01, BRW-R02, BRW-R03, BRW-R04
- `page-reading`: content script DOM extraction -> idempotent local summary -> BRW-R05, BRW-R06, BRW-R07
- `browser-tts`: validated summary -> browser speechSynthesis controls -> BRW-R08, BRW-R09
- `ai-summary`: extracted article text -> background provider adapter -> validated summary and takeaways -> BRW-R10, BRW-R11, BRW-R12, BRW-R13, BRW-R14
- `browser-popup`: browser action -> overlay processing narration and per-origin controls -> BRW-R15

## Error Handling

**startup:** return graphics initialization errors wrapped with context and preserve the original cause

**compositor:** ignore unsupported positioning resizing or floating results without crashing because compositor support varies

**idle-backend:** disable alerts when the D-Bus idle monitor is unavailable or errors, while the pet continues running

**message-data:** reject invalid oversized or corrupt message data and preserve the current active library

**tray-backend:** run without a tray when StatusNotifier registration fails; right-click exit remains available

**browser-content:** extraction or injection failures leave the page unchanged and hide only the overlay feature that failed

**browser-ai:** provider errors never expose keys or raw responses; use timeout retry validation and local-summary fallback

**browser-tts:** unsupported or blocked speech shows manual controls or an unavailable state without failing extraction


---
*Generated by `CHECK report` from `plan.yaml` — edit the source, not this file.*

