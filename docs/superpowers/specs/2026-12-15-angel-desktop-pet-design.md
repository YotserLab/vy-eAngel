# Angel Desktop Pet Design

## Goal

Create a Go desktop pet inspired by the classic Windows eSheep, using an original angel character. The first version prioritizes a portable, executable Ebitengine application over compositor-specific desktop integration.

## Context and constraints

- The workspace is new and initially empty.
- The current Linux session is Wayland (`XDG_SESSION_TYPE=wayland`, no `DISPLAY`).
- Wayland compositors may ignore or restrict global window positioning, always-on-top behavior, programmatic dragging, and inspection of other application windows.
- This version must not claim integration with windows owned by other applications.
- The pet must be original pixel art and must not copy eSheep assets.

## Approved approach

Use a portable Ebitengine v2 application with a transparent, undecorated window. The application simulates eSheep-like autonomous behavior internally while keeping the pet logic isolated for possible future X11 or Wayland backends.

## Architecture

- `main.go`: process entry point, window configuration, and startup error handling.
- `internal/pet/sprite.go`: palette, pixel-art frames, validation, and sprite rendering into images.
- `internal/pet/model.go`: deterministic pet state machine and movement rules, independent from Ebiten.
- `internal/pet/game.go`: Ebiten adapter connecting input, time, physics, rendering, and window operations.
- `internal/pet/model_test.go` and focused tests near the logic they verify.

## Behavior

The pet uses these states:

- `Flying`: moves horizontally, oscillates vertically with a sinusoidal offset, flips sprite direction, and occasionally changes speed or direction.
- `Falling`: accelerates downward under gravity until reaching the lower screen boundary.
- `Walking`: moves along the lower screen boundary for a limited period.
- `Sleeping`: remains mostly still for a limited period and uses a sleeping sprite.
- `Dragging`: follows mouse-driven window movement when supported; releasing the pet may transition to falling.

Additional behavior:

- The pet bounces horizontally at screen edges.
- A behavior timer selects the next autonomous transition through an injectable random source, allowing deterministic tests.
- Left mouse drag attempts to move the pet.
- Right mouse click exits the application.
- Wing animation alternates between wings-up and wings-down frames.
- Walking and sleeping have dedicated frames.

## Sprite system

Sprites are 16x16 pixel-art strings scaled by a constant factor. They are generated in memory at startup; there are no runtime asset files. Transparent pixels use alpha zero. The sprite builder treats inconsistent row lengths and unknown palette entries as invalid static asset definitions; tests must reject those cases before startup.

## Error handling

- Startup fails with a clear error when the graphical environment cannot be initialized.
- Invalid sprite definitions are programming errors and must be caught by tests.
- Window positioning and floating behavior are best-effort because Wayland compositors may not honor them.
- No secrets, credentials, network access, or external asset downloads are required.

## Testing and verification

- Unit-test horizontal edge collisions and direction reversal.
- Unit-test gravity and floor collision.
- Unit-test autonomous state transitions with deterministic random seeds.
- Unit-test sprite dimensions, palette references, and transparency.
- Run `go test ./...`, `go vet ./...`, and `go build ./...` before completion.
- Interactive visual verification may be impossible in the agent shell because the session is Wayland and no `DISPLAY` is exported; this limitation must be reported honestly.

## Non-goals for this version

- Walking on top of real third-party application windows.
- X11-specific window enumeration.
- Wayland layer-shell integration.
- Sound effects.
- Configurable themes or external sprite packs.
