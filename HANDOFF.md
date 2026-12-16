# HANDOFF

## Current state

vy-eAngel is a Go desktop pet using Ebitengine v2.10.7. The approved chibi vector visual, GNOME idle-time biblical alerts, Linux tray integration and manual message-sync architecture are implemented. The vy-spec gate is finished: 13 tasks done and 43 rules with code/test traceability.

Implemented behavior:

- Procedural chibi vector angel, with no external sprite/image/font assets.
- Normal canvas 96x112; alert canvas 260x200 while an alert is visible.
- GNOME/Mutter idle monitoring over session D-Bus, polled at most once per second.
- At 60 seconds idle, the angel shows a trumpet alert with a random biblical warning for 12 seconds; while idle continues, later alerts recur after 120-300 seconds. User activity hides and resets alerts.
- Embedded validated message library with 10 short warnings, mostly from Revelation.
- Linux tray icon using `fyne.io/systray`; menu contains exactly `Baixar mensagens do servidor` and `Sair`.
- The download item is intentionally disabled because the fixed public URL is still empty. No production network request is made while it is empty.
- Message sync client/cache are implemented and tested: HTTPS GET only, 5s timeout, 65536-byte cap, validation before activation, no concurrent sync, cache at `os.UserCacheDir()/vy-eangel/messages.json` preferred on later startups.
- Tray exit and right-click both terminate through the same logical exit request path.
- If idle or tray backends are unavailable, the pet continues running without them.

## Run

```sh
go run .
```

Built binary: `./bin/vy-eangel` (ignored by git). From the Flatpak shell, run it on the host with:

```sh
flatpak-spawn --host --directory="$PWD" ./bin/vy-eangel
```

The window is transparent, undecorated, floating when the compositor allows it, and skips the taskbar. Left mouse button drags the angel; right mouse button exits.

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
- The app does not detect or walk on real third-party windows.
- Linux idle monitoring currently supports GNOME/Mutter only. Other compositors fall back to no alerts.
- Tray integration is Linux-first; non-Linux platforms report unsupported and keep core pet behavior.
- `osv-scanner` was not installed during the final scan attempt. Trufflehog scan was clean.

## Planned roadmap

Draft vy-spec features 004-009 are planned but not implemented: companion expressions/reactions, autonomous behavior variation, alert customization, tray configuration, optional audio, platform packaging and window interaction. The roadmap has 12 todo tasks T14-T25; T14 is the first ready task. These features need explicit approval before implementation.

## Possible next steps

- Review and approve the draft feature roadmap, then implement T14-T25 through the vy-spec loop.
- Configure the fixed public HTTPS message URL, then enable the tray download item.
- If `gamepad: InotifyInit1 failed: too many open files` reappears, treat it as host inotify exhaustion: close inotify-heavy IDE/language-server processes or raise `fs.inotify.max_user_instances` with administrator privileges.
- Evaluate non-GNOME idle backends.
- Evaluate an X11 backend for real interaction with application windows.
- Evaluate compositor-specific Wayland overlay backends separately.
