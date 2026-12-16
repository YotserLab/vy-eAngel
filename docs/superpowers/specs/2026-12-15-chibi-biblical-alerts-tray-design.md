# Chibi Biblical Alerts and Tray Design

## Goal

Evolve the existing angel desktop pet in two coordinated directions:

1. replace the blocky 16x16 pixel-art look with the approved soft chibi/anime 2D visual;
2. add privacy-preserving idle detection that shows sparse biblical warning messages in a balloon, with the angel holding a recognizable trumpet;
3. add a Linux tray icon with an exit action and a disabled manual message-download action until the fixed public URL exists.

The authoritative machine-checkable requirements are in `spec/`; this document explains the approved design and the reasons behind it.

## Context and constraints

- The existing application is a Go/Ebitengine desktop pet with a pure movement state machine.
- The host session is GNOME Wayland with XWayland available; compositor positioning and always-on-top behavior remain best-effort.
- Wayland deliberately prevents legitimate global input capture. The design must not capture keystrokes, mouse movement, windows or typed content.
- GNOME/Mutter exposes system idle time through the session D-Bus interface `org.gnome.Mutter.IdleMonitor`.
- The host exposes the StatusNotifier D-Bus interface required by `fyne.io/systray`.
- The fixed public message URL does not exist yet. No URL will be invented.
- Linux is the only platform validated in this increment. Windows and macOS backends are out of scope for now.

## Approved architecture

- `internal/pet/model.go` keeps the existing pure movement state machine: flying, falling, walking, sleeping and dragging.
- `internal/pet/render.go` builds deterministic vector scene graphs and renders them with Ebitengine vector primitives.
- `internal/pet/game.go` adapts the pure model, alert state, rendering, input and compositor window operations.
- `internal/desktop/idle.go` defines the idle-provider interface and polling cache.
- `internal/desktop/idle_mutter_linux.go` implements the GNOME/Mutter D-Bus backend on Linux.
- `internal/desktop/idle_stub.go` reports unsupported idle monitoring on non-Linux platforms.
- `internal/desktop/alert.go` implements the pure alert scheduler with injectable clock and randomness.
- `internal/messages/` owns embedded messages, JSON validation, synchronization and cache logic.
- `internal/tray/` owns tray creation, menu state and exit requests behind testable interfaces.
- `main.go` composes the pet, idle backend, alert scheduler, tray and shutdown path.

The movement state machine and alert scheduler remain separate. Alerting is an overlay/visible mode, not a new movement state, so it does not entangle biblical warnings with physics transitions.

## Visual design

The normal scene uses a transparent 96x112 canvas. It contains the approved chibi elements: halo, compact rounded wings, oversized head, simple robe, soft cheeks and direction-aware face.

The alert scene uses a transparent 260x200 canvas. The larger canvas places a roomy balloon in a reserved top area, the angel below it, and a recognizable trumpet extending to the side. The balloon must not overlap the face, halo or trumpet. The trumpet is drawn with mouthpiece, narrow tube, valves and flared bell rather than as a simple beam.

The application requests the larger canvas only while an alert is visible. This reduces the transparent area that can intercept desktop clicks during normal operation. If a compositor ignores resizing or positioning, the application continues running.

Graphics are procedural and embedded. Runtime rendering uses no external image or font files. Text uses an embedded Go font.

## Idle and alert behavior

The app never captures input events. It only asks the operating system how long the user has been idle.

Exact behavior:

- the Linux backend reads `org.gnome.Mutter.IdleMonitor.GetIdletime` through session D-Bus;
- the provider is polled at most once per second;
- when idle time reaches 60000 milliseconds, a random biblical warning becomes visible;
- each alert remains visible for 12 seconds unless activity hides it first;
- after an alert hides, the next alert starts 120 to 300 seconds later, chosen uniformly through an injected random source, while the user remains idle;
- when idle time falls below 60000 milliseconds, the visible alert hides and the schedule resets;
- if the idle backend is unavailable or errors, alerts are disabled and the pet continues normally;
- on non-Linux platforms, the provider reports unsupported status and core pet behavior continues.

## Biblical message library

The embedded initial library contains at least eight short pt-BR warning messages. At least half reference Revelation; the rest may use closely related vigilance texts such as Matthew 25:13 or Luke 12:40. Messages are short paraphrases or brief scriptural phrases with references, avoiding dependence on one copyrighted translation.

Message data is JSON, version 1, with entries containing:

- unique non-empty `id` up to 64 characters;
- non-empty `text` up to 160 characters;
- non-empty `reference` up to 40 characters.

The library must be non-empty. Invalid data is rejected and never replaces the active library.

## Tray design

Linux tray integration uses `fyne.io/systray` v1.12.2. It matches the host StatusNotifier implementation, avoids GTK and provides `RunWithExternalLoop`, which is necessary because Ebitengine owns the main graphical loop.

The tray menu contains exactly:

- `Baixar mensagens do servidor`
- `Sair`

Because the fixed public URL is still undefined, the download item is visible but disabled. While the URL constant is empty, selecting download is impossible and no network request occurs.

`Sair` uses the same logical shutdown path as right-clicking the angel. If tray registration fails or StatusNotifier is unavailable, the pet continues without a tray and right-click exit remains available.

On non-Linux platforms, the tray provider reports unsupported status in this increment.

## Message synchronization architecture

The synchronization client is implemented and tested even though the production URL is empty and the menu item is disabled.

When a fixed public HTTPS URL is eventually configured:

- download happens only after explicit user selection;
- there is no background or automatic synchronization;
- the client uses HTTPS GET with a 5-second timeout;
- responses are limited to 65536 bytes;
- downloaded data must pass the same versioned JSON validation as the embedded library;
- valid data replaces the active library and is cached at `os.UserCacheDir()/vy-eangel/messages.json`;
- invalid, corrupt, oversized or unreachable downloads preserve the current library;
- repeated download selections while synchronization is already running are ignored.

## Error handling

- Graphics initialization errors keep their original cause.
- Compositor positioning, floating and resizing failures are non-fatal.
- Idle-monitor unavailability disables alerts without stopping the pet.
- Tray unavailability removes only tray integration.
- Invalid message data never replaces the last valid library.
- Network errors are contained in the synchronization path and never affect the embedded fallback.

## Testing and verification

- deterministic tests for the pure alert scheduler with fake clock and random source;
- fake idle providers for threshold, polling cache, error and unsupported behavior;
- schema validation tests for empty data, duplicate IDs, oversized fields and valid embedded data;
- `httptest` TLS tests for sync timeout, size limit, invalid data, valid replacement and concurrent selections;
- cache tests for valid load, corrupt fallback and preferred cache ordering;
- vector scene graph tests for deterministic output, dimensions, trumpet presence and balloon non-overlap;
- tray tests behind interfaces for menu labels, disabled state and shared exit request;
- verification before completion: `go test ./...`, `go vet ./...`, `go build ./...`, vy-spec `trace --strict`, `validate-code --strict`, OSV scan and trufflehog scan.

## vy-spec impact

The change is represented as two approved features:

- `002-chibi-biblical-alerts`: visual redesign, idle monitoring, alert scheduler and embedded message library;
- `003-tray-message-sync`: tray icon, exit action, disabled download item and sync/cache architecture.

The `pet` domain remains focused on behavior and rendering. A new `desktop` domain owns operating-system integration, idle alerts, messages, tray and synchronization.

## Non-goals

- global keylogging or mouse tracking;
- capturing or inspecting other applications;
- sound effects;
- background synchronization;
- automatic server discovery;
- validated Windows/macOS idle or tray backends in this increment;
- inventing or hard-coding a placeholder public message URL.
