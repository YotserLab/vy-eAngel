# HANDOFF

## Current state

vy-eAngel is a Go desktop pet using Ebitengine v2.10.7. The chibi vector visual, biblical idle alerts, Linux tray integration, manual message-sync architecture, enhancement roadmap, diagnostic flags and intentional-exit shortcut are implemented through T28. Feature 012, the browser AI companion extension, is planned as a draft but not implemented: T29-T35 remain todo.

Planned browser extension state:

- Feature `012-browser-ai-companion` is draft. It adds a Chrome/Firefox Manifest V3 TypeScript/Canvas companion overlay, automatic readability-style extraction on visible normal http/https pages, deterministic local summaries, browser speechSynthesis narration and optional user-configured AI summaries/takeaways.
- Planned AI providers: Gemini, Groq, OpenRouter, DeepSeek, OpenAI, Mistral and one custom OpenAI-compatible HTTPS endpoint. Provider keys are saved only after explicit local-or-sync storage choice; AI calls are isolated in the extension background worker.
- Privacy safeguards in the draft: no form values, cookies, browser storage, history or page secrets; extracted article text capped at 12000 characters; original extracted text discarded after processing; broad host access is required because automatic processing was chosen; per-origin disable and confirmed cache clearing are planned.
- Browser TTS is the only narration backend in this increment. edge-tts and a self-hosted TTS proxy are explicitly out of scope.
- The first browser increment includes manual alert preview but not automatic browser idle-triggered biblical alerts.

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
- Tray integration is Linux-first; non-Linux platforms report unsupported and keep core pet behavior.
- `osv-scanner` was not installed during the final scan attempt. Trufflehog scan was clean.

## Possible next steps

- Review and approve feature 012, then implement T29-T35. First task: T29, cross-browser Manifest V3 TypeScript extension scaffold.
- Configure the fixed public HTTPS message URL, then enable the tray download item.
- Add tray UI controls for theme filter, quiet hours, sound and monitor selection if desired; these are currently persistent config-file settings.
- Improve X11 perch behavior with real window-close/move tracking and multi-monitor coordinate validation.
- Implement compositor-specific Wayland overlay/window backends only as separate experimental work.
- If `gamepad: InotifyInit1 failed: too many open files` reappears, treat it as host inotify exhaustion: close inotify-heavy IDE/language-server processes or raise `fs.inotify.max_user_instances` with administrator privileges.
