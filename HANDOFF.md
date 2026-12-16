# HANDOFF

## Current state

vy-eAngel is a Go desktop pet prototype using Ebitengine v2.10.7. The first version is implemented and the vy-spec gate is finished: 7 tasks done, 14 rules with code and test traceability. A runtime startup bug involving `ebiten.Monitor()` being unavailable before `RunGame` is fixed and committed in `e7fe0b9`.

A new feature is in brainstorming: idle-time biblical alert balloons, plus a visual redesign toward a chibi/anime 2D angel. No code for that feature has been written yet; the spec must be updated first.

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

- Visually tune sprite art and behavior timings in a real graphical session.
- Evaluate an X11 backend for real interaction with application windows.
- Evaluate compositor-specific Wayland overlay backends separately.
