# Spec (generated; do not edit)

**Desktop pet for a Linux user who wants a lightweight original angel companion inspired by eSheep.**  (size S)

**Users:** user: Person running the pet on a local graphical desktop

**Scope:** animated angel desktop pet; autonomous flying falling walking and sleeping behavior; mouse dragging and right-click exit; in-memory pixel-art sprites

**Out of scope:** walking on real third-party application windows; X11 window enumeration; Wayland layer-shell integration; sound effects; network synchronization; external sprite packs; user accounts or multiplayer

## pet (PET) - Autonomous behavior, rendering and user interaction of the angel desktop pet.
- **Pet**: x, y, vx, vy, state, tick
- States Pet: flying -> falling -> walking -> sleeping -> flying; dragging -> falling | walking
- `PET-R01` In the flying state, horizontal speed magnitude stays between 0.8 and 1.5 pixels per update and vertical oscillation uses amplitude 1.5 pixels with angular step 0.08 radians per update.
- `PET-R02` When the pet reaches a horizontal screen boundary, horizontal velocity reverses and the x coordinate remains inside the screen.
- `PET-R03` In the falling state, vertical velocity increases by 0.35 pixels per update squared until the floor boundary, where the state becomes walking.
- `PET-R04` In the walking state, horizontal speed magnitude is 0.8 pixels per update and the state lasts 180 to 420 updates before transitioning to flying or sleeping through an injected random source.
- `PET-R05` In the sleeping state, the pet remains at the floor for 240 to 600 updates before returning to flying.
- `PET-R06` While the left mouse button is dragging the pet, autonomous physics is paused and the pet follows cursor-driven window movement when the compositor allows it.
- `PET-R07` When a drag ends, the pet transitions to falling if above the floor or walking if already at the floor.
- `PET-R08` Pressing the right mouse button closes the application.
- `PET-R09` The rendered sprite faces the horizontal movement direction; negative horizontal velocity mirrors the sprite.
- `PET-R10` Every sprite definition has exactly 16 rows of 16 characters and uses only defined palette colors or transparency.
- `PET-R11` Runtime uses no network access and no external image asset files.
- `PET-R12` If window positioning or always-on-top is unsupported by the compositor, the application continues running and animating the sprite instead of crashing, even when desktop movement is ignored.

**Stories:**
- `PET-UC01` [P1] User launches the app and watches the angel fly autonomously (PET-R01, PET-R02, PET-R09, PET-R10, PET-R11)
  - Given the app is launched, when updates run, then the angel moves horizontally with animated wings
  - Given the angel reaches a screen edge, when the next update runs, then it reverses direction and stays inside the screen
- `PET-UC02` [P1] User drags the angel and releases it (PET-R06, PET-R07, PET-R12)
  - Given the angel is visible, when the user drags with the left mouse button, then autonomous physics pauses
  - Given a drag ends above the floor, when the button is released, then the angel starts falling
  - Given a compositor that ignores window positioning, when the user drags, then the app continues running
- `PET-UC03` [P1] User observes eSheep-like falling walking and sleeping behavior (PET-R03, PET-R04, PET-R05)
  - Given the angel is falling, when it reaches the floor, then it starts walking
  - Given the angel walked for its bounded duration, when the behavior timer expires, then it flies or sleeps
  - Given the angel slept for its bounded duration, when the timer expires, then it returns to flying
- `PET-UC04` [P1] User closes the desktop pet (PET-R08)
  - Given the angel is visible, when the user presses the right mouse button, then the application exits

## Non-functional
- `NF01` The application targets the Ebitengine default update cadence of 60 updates per second.
- `NF02` Runtime dependencies are pinned through go.mod and go.sum, and dependency vulnerability scanning is part of completion verification.
- `NF03` Graphics initialization failures are returned with their original cause.

## Assumptions (assumed, not confirmed)
- `A01` Single-user local desktop application with no login.
- `A02` The Wayland compositor may ignore window positioning or always-on-top requests.
- `A03` Version 1 does not interact with windows owned by other applications.

## Constraints
- **team**: 1 developer
- **budget_monthly**: R$ 0
- **infra_allowed**: ['local-linux-desktop']
- **infra_forbidden**: ['network-services', 'cloud-infrastructure']

---
Gate status: OK
