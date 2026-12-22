# HANDOFF

## Current state

Feature 017 monitor-travel implemented (T49-T50 done, all gates passing): monitor layout detected via Mutter DisplayConfig D-Bus (refreshed every ~30s), angel crosses shared monitor edges during autonomous movement, floor follows the containing monitor, bounces only at outer desktop edges. Single-monitor physics byte-identical to before. About panel fix: own scaled canvas (was invisible in the tiny pet window).

Feature 016 pomodoro-timer implemented (T46-T48 done, all gates passing): pomodoro cycles (25/5 default, long break 15min every 4th cycle), timer presets 5/10/15/30min and stopwatch, driven from the "Tempo de foco" drill-in submenu in the context menu. Procedural plaque near the pet shows mm:ss, click toggles pause. Completion fires the standard trumpet alert with focus messages instead of verses; nothing restarts automatically. Durations configurable via config file focus_minutes/break_minutes/long_break_minutes with per-field default fallback.

Feature 015 pet-context-menu implemented (T43-T45 done, all gates passing): in-window procedural context menu toggled by plain right-click (Ctrl+RMB still direct exit), 6 actions (test alert, copy reference with non-fatal feedback, 30min vigilance pause with auto-expiry, pet/affection overlay animation bounded at 180 updates, about panel with version+repo, exit), keyboard navigable, physics paused while open. Alert readability rework: alert mode displays at 1.8x scale (468x360 window) with vector-crisp scaling and final-size font rasterization; balloon extended, 96-char pages, reference anchored below text.

vy-eAngel is a Go desktop pet using Ebitengine v2.10.7. The chibi vector visual, biblical idle alerts, Linux tray integration, manual message-sync architecture, enhancement roadmap, diagnostic flags and intentional-exit shortcut are implemented through T28. Feature 012, the browser AI companion extension, is implemented in `webextension/` (T29-T36 done, all vy-spec gates passing).

Browser extension state:

- Chrome/Firefox Manifest V3 TypeScript strict + Canvas 2D companion overlay in an isolated shadow DOM. Build with `cd webextension && npm run build`; outputs in `dist/chrome` and `dist/firefox`. Tests: `npm test` (vitest, 79 tests), typecheck `npm run typecheck`.
- Automatic readability-style extraction (@mozilla/readability) on visible normal http/https pages; hidden tabs defer. Idempotent per URL+content hash, at most one concurrent automatic AI request.
- Without AI: deterministic extractive local summary (max 5 sentences/700 chars). With AI: validated summary (max 1000 chars) plus 3-5 takeaways (max 160 chars each); 20s timeout, one retry on network/5xx, no retry on 4xx, fallback to local summary with non-sensitive warning.
- AI providers: Gemini, Groq, OpenRouter, DeepSeek, OpenAI, Mistral or custom OpenAI-compatible HTTPS endpoint. Keys stored in local or sync storage only after explicit user choice; AI requests only from the background worker; extracted article text capped at 12000 chars, original text discarded after processing.
- TTS uses browser speechSynthesis only. Voice follows the detected page language with pt-BR fallback; explicit user voice choice wins. Keyboard shortcuts Alt+Shift+P (play/pause toggle) and Alt+Shift+S (stop) are ignored in editable fields. Narration panel has close (keeps playback) and reopen buttons.
- Popup menu: per-origin pet visibility and processing toggles, read page now, test alert, narration controls, confirmed cache clearing and AI settings access (opens options page). Automatic browser idle biblical alerts remain out of scope.
- Optional external neural TTS (feature 013, disabled by default): OpenAI-compatible speech endpoints (edge-tts-proxy style) or official Azure Speech with key+region, voice name such as pt-BR-FranciscaNeural/pt-BR-AntonioNeural. Mandatory consent before enabling, explicit local/sync key storage, background-only requests with 20s timeout and single retry, audio transferred as base64 data URLs. Failure falls back to browser speechSynthesis with a non-sensitive warning. Configuration is in the options page section "Voz neural externa (opcional)".

Implemented behavior:

- Procedural chibi vector angel with no external sprite/image/font assets.
- Normal canvas 96x112; alert canvas 260x200 while an alert is visible.
- Flying, falling, walking, sleeping and dragging states, plus bounded expressive reactions: blinking, cursor gaze, wave on short click, surprised drag face, open-wing drop reaction, sparse sitting/stretching/looking-around accents and varied horizontal flight motion.
- GNOME/Mutter idle monitoring over session D-Bus, polled at most once per second, with an X11 `xprintidle` fallback when available.
- Biblical trumpet alerts: default 60s idle threshold, 12s visibility and sparse recurrence. Threshold/frequency can be changed through tray settings.
- Message library supports optional canonical themes and long messages up to 500 characters, rendered in deterministic 160-character pages while preserving the reference.
- Configuration is stored as validated JSON at `os.UserConfigDir()/vy-eangel/config.json`; corrupt or invalid data falls back to defaults.
- Tray controls include alert enable/disable, 30/60/120s thresholds, sparse/normal/frequent recurrence, immediate test alert, copy-reference action, server download and exit. Test previews remain visible for the normal alert duration even though clicking the tray resets system idle time.
- Copy-reference uses `wl-copy` or `xclip` when available; clipboard helper absence is non-fatal.
- Optional embedded trumpet audio exists but is disabled by default (`sound_enabled` in config). Volume is bounded from 0 to 1.
- Monitor selection is available through the validated `monitor` config field; invalid values fall back to the primary monitor.
- Linux packaging assets are in `packaging/` (`vy-eangel.desktop` and `icon.png`). Optional autostart helpers write or remove `os.UserConfigDir()/autostart/vy-eangel.desktop`; autostart is not enabled unless explicitly requested.
- Experimental X11 window perching uses active/top-level window geometry only. It never reads window contents or input. On Wayland it reports unsupported and core pet behavior continues.
- When the larger alert canvas appears, the window origin is clamped inside monitor bounds so the balloon is not expanded off-screen near the floor or right edge.
- Diagnostic command-line flags: `--test-alert`, `--exit-after=<duration>`, `--no-tray` and `--no-perch`. They affect only the current process and do not overwrite persistent configuration.
- Linux tray icon uses `fyne.io/systray`. `Baixar mensagens do servidor` remains intentionally disabled because the fixed public URL is still empty; no production network request is made while it is empty.
- Message sync client/cache are implemented and tested: HTTPS GET only, 5s timeout, 65536-byte cap, validation before activation, no concurrent sync, cache at `os.UserCacheDir()/vy-eangel/messages.json` preferred on later startups.
- Tray exit terminates through the same logical exit request path. Direct mouse termination requires Ctrl plus right click so accidental plain right clicks do not close the pet.
- If idle, tray, clipboard, audio or window backends are unavailable, the pet continues running without them.

## Run

```sh
go run .
```

Built binary: `./bin/vy-eangel` (ignored by git). From the Flatpak shell, run it on the host with:

```sh
flatpak-spawn --host --directory="$PWD" ./bin/vy-eangel
```

Diagnostic examples:

```sh
flatpak-spawn --host --directory="$PWD" ./bin/vy-eangel --test-alert --exit-after=8s
flatpak-spawn --host --directory="$PWD" ./bin/vy-eangel --test-alert --exit-after=8s --no-tray --no-perch
```

The window is transparent, undecorated, floating when the compositor allows it, and skips the taskbar. Left mouse button drags the angel; a short left click waves; plain right click does not exit. Ctrl plus right mouse button exits intentionally, and tray exit remains available.

## Verify

```sh
go test -count=1 ./...
go test -race ./...
go vet ./...
go build ./...
uv run /var/home/can/.var/app/ai.devin.Desktop/config/devin/skills/vy-spec/scripts/check.py check --plan
uv run /var/home/can/.var/app/ai.devin.Desktop/config/devin/skills/vy-spec/scripts/check.py trace --strict
uv run /var/home/can/.var/app/ai.devin.Desktop/config/devin/skills/vy-spec/scripts/check.py validate-code --strict
```

## Important constraints

- The current session is Wayland; compositors may ignore global window positioning, resizing and always-on-top requests.
- X11 perching is experimental and sparse. Wayland compositor-specific perch backends are not implemented; unsupported backends must preserve normal pet behavior.
- The X11 idle fallback requires the external `xprintidle` command; GNOME/Mutter remains the primary provider.
- Tray integration works on Linux and Windows (fyne/systray, pure Go cross-compile); other platforms report unsupported and keep core pet behavior. Files with `_linux`/`_windows` suffixes carry implicit build constraints that explicit `//go:build` tags cannot override — platform-shared code must live in neutrally named files.
- `osv-scanner` was not installed during the final scan attempt. Trufflehog scan was clean.

## Possible next steps

- Validate Windows behavior on a machine with working OpenGL (physical GPU drivers or VM with 3D acceleration); without it the app runs in opaque fallback mode. v0.2.1 published with startup file logging, ICO tray fix and automatic opaque relaunch.
- Implement feature 015-pet-context-menu (planned, draft awaiting approval): T43 menu rendering/input first.
- Configure the fixed public HTTPS message URL, then enable the tray download item.
- Add tray UI controls for theme filter, quiet hours, sound and monitor selection if desired; these are currently persistent config-file settings.
- Improve X11 perch behavior with real window-close/move tracking and multi-monitor coordinate validation.
- Implement compositor-specific Wayland overlay/window backends only as separate experimental work.
- If `gamepad: InotifyInit1 failed: too many open files` reappears, treat it as host inotify exhaustion: close inotify-heavy IDE/language-server processes or raise `fs.inotify.max_user_instances` with administrator privileges.

## Estado atual

Feature 019-web-panel FINISHED (58 tasks, 176 rules). Painel web em http://127.0.0.1:8461 — CRUD de lembretes, configs, status ao vivo, hot reload. Pendente: validação do usuário (lembretes, painel, travessia de monitores).
