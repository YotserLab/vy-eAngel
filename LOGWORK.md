# LOGWORK

## 2026-12-15

- Created the initial Go module `github.com/yotserlab/vy-eangel` with Ebitengine v2.10.7 pinned in `go.mod`/`go.sum`.
- Implemented embedded 16x16 pixel-art angel sprites with palette validation and 4x scaling; no external runtime assets.
- Implemented the pure pet state machine with flying, falling, walking, sleeping and dragging states, deterministic injected randomness, edge collision, gravity, autonomous flight timers and cruising ascent.
- Implemented the Ebiten adapter with transparent undecorated window, best-effort compositor positioning, mouse drag/release behavior, sprite mirroring and right-click termination through `ebiten.Termination`.
- Adopted vy-spec size S; final gate reports 7 tasks done and 14 rules with code and test coverage.
- Verification completed: `go test -count=1 ./...`, `go vet ./...`, `go build ./...`, vy-spec `trace --strict`, `validate-code --strict` and `finish` passed.
- Dependency scan with OSV scanner v2.7.1 reported no issues. Trufflehog filesystem scan reported zero verified or unverified secrets before commit.
- Runtime smoke test exposed that `ebiten.Monitor()` may be unavailable before `RunGame`; fixed startup to use fallback dimensions and synchronize the real monitor size lazily during updates. Tests, vet, build and `validate-code --strict` passed; committed as `e7fe0b9`.
- Generated local binary `bin/vy-eangel`; the artifact remains ignored by git. In the Flatpak shell the app needs `flatpak-spawn --host` because the sandbox lacks X11 `DISPLAY`; the host has XWayland on `:0`.
- Approved design for chibi vector rendering, privacy-preserving GNOME idle alerts, trumpet balloon scenes and Linux tray integration. Created vy-spec features `002-chibi-biblical-alerts` and `003-tray-message-sync`; `check --plan` passes with 2 domains, 43 traced rule IDs including sub-rules, 13 tasks and no open questions. Committed as `cf9c0a1`.
- Completed T08: replaced embedded 16x16 pixel sprites with deterministic procedural chibi vector scene graphs, including bounded normal/alert canvases and trumpet-balloon alert layout. Removed obsolete pixel sprite files as part of the approved PET-UC05 visual replacement.

- Completed T09: implemented GNOME/Mutter idle monitoring through session D-Bus with one-per-second polling cache and safe fallback when the provider is unavailable or errors.
- Completed T10: added the embedded versioned biblical message library with strict validation, ten initial messages, majority Revelation coverage and non-destructive replacement semantics.
- Completed T11: added the deterministic alert scheduler (60s idle threshold, 12s visibility, 120-300s sparse recurrence, activity reset) and integrated dynamic trumpet-balloon rendering with embedded Go font text.
- Completed T12: added Linux StatusNotifier tray integration using `fyne.io/systray`, an embedded generated PNG icon, exactly two menu items, disabled offline download item while the public URL is empty, and tray exit through the shared termination channel. Non-Linux tray startup reports unsupported.
- Completed T13: added the manual HTTPS message sync client with 5s timeout, 65536-byte response cap, schema validation before activation, concurrent-download guard, validated local cache and cache-preferred startup loading.
- Final vy-spec gate for features 002/003: 13 tasks done, 43 rules with code and test coverage; `trace --strict`, `validate-code --strict`, `check --plan` and `finish` passed. Feature records were marked done.
- Verification after implementation: `go test -race ./...`, `go vet ./...` and `go build ./...` passed. Runtime smoke test through `flatpak-spawn --host` ran for six seconds without startup errors; timeout termination was expected. Trufflehog filesystem scan found zero verified or unverified secrets. `osv-scanner` is not installed in this environment, so the dependency scan could not be rerun.
- Deviation/leftover: the fixed public message URL remains intentionally empty, so the download menu item is visible but disabled and production networking is inert until the URL is configured. The older host runtime error `gamepad: InotifyInit1 failed: too many open files` remains a separate unresolved investigation.
- Investigated the intermittent `gamepad: InotifyInit1 failed: too many open files` startup error. It comes from Ebitengine Linux gamepad initialization creating an inotify instance for `/dev/input`. The host shows `fs.inotify.max_user_instances=128` while many desktop/IDE/language-server processes hold inotify FDs, so the failure is environmental and intermittent rather than a vy-eAngel logic bug. No code change is appropriate because the pet cannot disable Ebitengine gamepad initialization through a supported public option; mitigation is closing inotify-heavy processes or raising the host sysctl with administrator privileges.
