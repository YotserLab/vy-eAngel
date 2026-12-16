# HANDOFF

## Current state

vy-eAngel is a Go desktop pet prototype using Ebitengine v2.10.7. The first version is implemented and the vy-spec gate is finished: 7 tasks done, 14 rules with code and test traceability. A runtime startup bug involving `ebiten.Monitor()` being unavailable before `RunGame` is fixed and committed in `e7fe0b9`.

Two new features are specified and committed but not implemented: chibi/anime vector rendering with idle-time biblical trumpet alerts, and Linux tray integration with a disabled message-download item until the fixed public URL exists. The vy-spec plan is valid: 13 total tasks, with T08-T13 pending. Implementation must follow the vy-spec task loop.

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
go vet ./...
go build ./...
uv run /var/home/can/.var/app/ai.devin.Desktop/config/devin/skills/vy-spec/scripts/check.py check --plan
uv run /var/home/can/.var/app/ai.devin.Desktop/config/devin/skills/vy-spec/scripts/check.py validate-code --strict
```

## Important constraints

- The current session is Wayland; compositors may ignore global window positioning and always-on-top requests.
- Version 1 does not detect or walk on real third-party windows.
- Sprites are embedded 16x16 pixel art scaled 4x; there are no external assets or network access at runtime.

## Possible next steps

- Implement T08-T13 after the written spec review is approved.
- Investigate the runtime startup error `gamepad: InotifyInit1 failed: too many open files` seen on the host.
- Evaluate an X11 backend for real interaction with application windows.
- Evaluate compositor-specific Wayland overlay backends separately.
