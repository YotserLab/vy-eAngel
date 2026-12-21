# Spec (generated; do not edit)

**Angel companion for Linux desktop and browser users who want a lightweight original chibi pet with vigilance alerts and accessible page reading.**  (size L)

**Users:** user: Person running the pet on a local graphical desktop or browser; extension_background: Browser extension background worker acting locally on behalf of the user

**Scope:** animated autonomous angel desktop pet with mouse interaction; procedural chibi vector rendering expressive reactions and varied autonomous motion; Linux idle detection and biblical warning balloon alerts; configurable alert themes pagination filtering quiet hours and reference access; Linux tray icon settings test alert download and exit actions; manual HTTPS message synchronization and small local JSON cache or configuration; optional disabled-by-default embedded alert audio; desktop platform packaging monitor selection and fallback idle providers; experimental X11 window interaction and Wayland backend research; Chrome and Firefox browser extension overlay companion; readability-style automatic page extraction with local summaries and browser TTS; optional user-configured AI summaries and takeaways using external provider APIs

**Out of scope:** external sprite packs; user accounts or multiplayer; automatic or background message synchronization; automatic or background audio playback when alerts are disabled; global input capture or keylogging; window interaction backends for compositors without a supported public API; browser overlay outside the active tab or outside the browser window; edge-tts or a self-hosted TTS proxy in the browser extension increment; automatic extraction of form values cookies browser storage or page secrets; readability extraction from PDFs DRM-protected media or non-HTML document viewers; publishing or distributing the extension in browser stores; automatic browser idle-triggered biblical alerts in the first browser extension increment

## pet (PET) - Autonomous behavior, vector rendering and direct user interaction of the angel desktop pet.
- **Pet**: x, y, vx, vy, state, tick
- States Pet: flying -> falling -> walking -> sleeping -> flying; dragging -> falling | walking
- `PET-R01` In the flying state, horizontal speed magnitude stays between 0.8 and 1.5 pixels per update and vertical oscillation uses amplitude 1.5 pixels with angular step 0.08 radians per update.
- `PET-R02` When the pet reaches a horizontal screen boundary, horizontal velocity reverses and the x coordinate remains inside the screen.
- `PET-R03` In the falling state, vertical velocity increases by 0.35 pixels per update squared until the floor boundary, where the state becomes walking.
- `PET-R04` In the walking state, horizontal speed magnitude is 0.8 pixels per update and the state lasts 180 to 420 updates before transitioning to flying or sleeping through an injected random source.
- `PET-R05` In the sleeping state, the pet remains at the floor for 240 to 600 updates before returning to flying.
- `PET-R06` While the left mouse button is dragging the pet, autonomous physics is paused and the pet follows cursor-driven window movement when the compositor allows it.
- `PET-R07` When a drag ends, the pet transitions to falling if above the floor or walking if already at the floor.
- `PET-R08` Pressing Ctrl plus the right mouse button closes the application; a plain right mouse click does not close it.
- `PET-R09` The rendered sprite faces the horizontal movement direction; negative horizontal velocity mirrors the sprite.
- `PET-R10` {'summary': 'Procedural angel scenes are deterministic and bounded to their declared transparent canvases', 'parts': {'PET-R10a': 'The same pet state, tick, movement direction and alert flag produce the same vector scene graph.', 'PET-R10b': 'The normal vector scene fits within a 96 by 112 pixel transparent canvas.', 'PET-R10c': 'The alert vector scene fits within a 260 by 200 pixel transparent canvas.'}}
- `PET-R11` Application graphical rendering uses no external image or font asset files at runtime.
- `PET-R12` If window positioning, resizing or always-on-top is unsupported by the compositor, the application continues running and animating the sprite instead of crashing, even when desktop movement is ignored.
- `PET-R13` In the flying state, the pet transitions to falling after 180 to 420 updates through an injected random source.
- `PET-R14` When flying begins below the cruising altitude of 140 pixels above the floor, the flight base rises 2 pixels per update until reaching that altitude.
- `PET-R15` {'summary': 'Chibi normal and alert scenes are visually distinct and keep the biblical balloon unobstructed', 'parts': {'PET-R15a': 'Normal rendering includes a halo, rounded wings, oversized head, simple robe and direction-aware face.', 'PET-R15b': 'Alert rendering includes a recognizable trumpet and positions the message balloon in a top area that does not overlap the angel face, halo or trumpet.'}}

**Stories:**
- `PET-UC01` [P1] User launches the app and watches the angel fly autonomously (PET-R01, PET-R02, PET-R09, PET-R10, PET-R11)
  - Given the app is launched, when updates run, then the angel moves horizontally with animated wings
  - Given the angel reaches a screen edge, when the next update runs, then it reverses direction and stays inside the screen
- `PET-UC02` [P1] User drags the angel and releases it (PET-R06, PET-R07, PET-R12)
  - Given the angel is visible, when the user drags with the left mouse button, then autonomous physics pauses
  - Given a drag ends above the floor, when the button is released, then the angel starts falling
  - Given a compositor that ignores window positioning, when the user drags, then the app continues running
- `PET-UC03` [P1] User observes eSheep-like falling walking and sleeping behavior (PET-R03, PET-R04, PET-R05, PET-R13, PET-R14)
  - Given the angel is flying, when the flight timer expires, then it starts falling
  - Given the angel is falling, when it reaches the floor, then it starts walking
  - Given the angel starts flying below cruising altitude, when updates run, then it rises until cruising altitude
  - Given the angel walked for its bounded duration, when the behavior timer expires, then it flies or sleeps
  - Given the angel slept for its bounded duration, when the timer expires, then it returns to flying
- `PET-UC04` [P1] User closes the desktop pet (PET-R08)
  - Given the angel is visible, when the user presses the right mouse button without Ctrl, then the application keeps running
  - Given the angel is visible, when the user presses Ctrl plus the right mouse button, then the application exits
- `PET-UC05` [P1] User sees a soft chibi 2D angel instead of blocky pixel art (PET-R10, PET-R11, PET-R15)
  - Given the same behavior state and tick, when the scene is built twice, then both vector scene graphs are identical
  - Given normal rendering, when the scene is measured, then it fits the 96 by 112 transparent canvas
  - Given alert rendering, when the scene is built, then it contains a trumpet and an unobstructed top balloon

## desktop (DSK) - Operating-system integration for idle monitoring, biblical alerts, tray control and message synchronization.
- **IdleStatus**: available, idle_milliseconds
- **Alert**: state, message_id, visible_until, next_at
- **Message**: id, text, reference
- **TrayMenu**: download_enabled, exit_requested
- **MessageLibrary**: source, version, messages
- States Alert: hidden -> visible -> hidden
- States MessageLibrary: embedded -> cached-validated -> synchronized-validated
- `DSK-R01` On Linux, system idle time is read from org.gnome.Mutter.IdleMonitor.GetIdletime through the session D-Bus as milliseconds.
- `DSK-R02` {'summary': 'Idle monitoring remains inexpensive and degrades safely', 'parts': {'DSK-R02a': 'The idle provider is polled at most once per second.', 'DSK-R02b': 'If the idle provider is unavailable or returns an error, alerts are disabled and the pet continues running.'}}
- `DSK-R03` When system idle time reaches the configured threshold, defaulting to 60000 milliseconds, the alert controller shows a random eligible message through an injected random source.
- `DSK-R04` An alert message remains visible for 12 seconds unless user activity hides it earlier.
- `DSK-R05` While the user remains idle after an alert hides, the next alert starts after a random interval from the configured recurrence profile; the default sparse profile is uniformly distributed from 120 to 300 seconds inclusive.
- `DSK-R06` When system idle time falls below 60000 milliseconds, any visible alert is hidden and the alert schedule resets.
- `DSK-R07` {'summary': 'Message libraries use versioned validated JSON data', 'parts': {'DSK-R07a': 'Message library JSON has version 1 and a non-empty messages list whose entries have unique id up to 64 characters, text up to 500 characters and reference up to 40 characters.', 'DSK-R07b': 'Invalid message data is rejected and never replaces the active library.', 'DSK-R07c': 'The embedded library contains at least 8 messages, and at least half of them reference Revelation.'}}
- `DSK-R08` On Linux and Windows, the application registers a tray icon through fyne.io/systray platform integration; if the tray backend is unavailable, the pet continues without a tray.
- `DSK-R09` The tray menu contains the download and exit actions plus a clearly separated settings area; settings items never duplicate or replace the download and exit actions.
- `DSK-R10` While the fixed public message URL is empty, the tray download item is visible and disabled and no network request is made.
- `DSK-R11` Selecting the tray item "Sair" requests application termination through the same shutdown path as the right mouse button.
- `DSK-R12` {'summary': 'Manual message synchronization is constrained and non-destructive', 'parts': {'DSK-R12a': 'Message downloads use HTTPS GET with a timeout of 5 seconds and a response limit of 65536 bytes.', 'DSK-R12b': 'Network access occurs only after the user selects the download item; no background synchronization occurs.', 'DSK-R12c': 'A downloaded library replaces the active library only after schema validation succeeds.', 'DSK-R12d': 'Concurrent or repeated download selections while synchronization is already running are ignored.'}}
- `DSK-R13` A validated downloaded library is cached at os.UserCacheDir()/vy-eangel/messages.json and preferred over the embedded library on later startups.
- `DSK-R14` On platforms without a supported idle or tray backend, providers report unsupported status and the pet continues running with core behavior.
- `DSK-R15` Windows idle monitoring uses the user32 GetLastInputInfo API through golang.org/x/sys/windows, computing idle milliseconds from the tick count with 32-bit wraparound-safe subtraction while preserving the one-second polling and safe-degradation rules.

**Stories:**
- `DSK-UC01` [P1] User leaves the computer and receives sparse biblical warning alerts (DSK-R01, DSK-R02, DSK-R03, DSK-R04, DSK-R05, DSK-R06)
  - Given the system is idle for 59999 milliseconds, when the alert controller updates, then no alert is shown
  - Given the system is idle for 60000 milliseconds, when the alert controller updates, then a random biblical warning becomes visible
  - Given an alert is visible, when system idle time falls below 60000 milliseconds, then the alert hides and the schedule resets
  - Given an alert has been visible for 12 seconds, when the user remains idle, then it hides until the next random interval
- `DSK-UC02` [P1] User receives alerts from a valid embedded biblical message library (DSK-R07)
  - Given the embedded library, when startup loads messages, then every entry has unique id text and reference
  - Given the embedded library, when startup loads messages, then it has at least 8 messages and at least half reference Revelation
  - Given invalid message data, when validation runs, then it is rejected and does not replace the active library
- `DSK-UC03` [P2] User runs the pet on Windows with idle alerts tray clipboard and optional autostart (DSK-R08, DSK-R14, DSK-R15, INT-R14, INT-R15)
  - Given Windows, when the user is idle beyond the threshold, then a biblical alert appears through the GetLastInputInfo backend
  - Given Windows, when the tray opens, then the same settings and exit actions are available
  - Given Windows without the clipboard helper, when copying a reference, then the failure is non-fatal
- `DSK-UC04` [P2] User manually downloads a validated replacement message library (DSK-R12, DSK-R13)
  - Given a configured HTTPS URL, when the user selects download, then the client performs one GET with a 5 second timeout
  - Given a valid downloaded library, when validation succeeds, then it is cached and preferred on later startups
  - Given invalid or oversized downloaded data, when validation finishes, then the active library remains unchanged
  - Given a synchronization is already running, when the user selects download again, then the repeated selection is ignored

## companion (CMP) - Expressions, direct reactions, autonomous variety and subtle visual effects that make the angel feel alive.
- **Expression**: [, s, t, a, t, e, ,, s, t, a, r, t, e, d, _, t, i, c, k, ,, d, u, r, a, t, i, o, n, ]
- **Reaction**: [, t, r, i, g, g, e, r, ,, s, t, a, t, e, ,, s, t, a, r, t, e, d, _, t, i, c, k, ]
- **CompanionAction**: [, k, i, n, d, ,, s, t, a, r, t, e, d, _, t, i, c, k, ,, d, u, r, a, t, i, o, n, ]
- States Expression: neutral -> blinking | surprised | serious | yawning -> neutral
- States CompanionAction: inactive -> sitting | stretching | observing | gliding | circling -> inactive
- `CMP-R01` The angel blinks at deterministic random intervals of 180 to 600 updates through an injected random source, and each blink lasts 6 to 10 updates.
- `CMP-R02` When the cursor is within 160 pixels of the angel, eye highlights or pupils bias toward the cursor without moving the pet body.
- `CMP-R03` A single left click on the angel triggers a wave reaction lasting 30 to 45 updates unless a drag is active.
- `CMP-R04` While dragged, the angel uses a surprised expression; when released more than 120 pixels above the floor, the wings open prominently during the first 30 falling updates.
- `CMP-R05` The pet occasionally performs sitting, stretching or looking-around actions at sparse deterministic random intervals through an injected random source, without replacing the core movement states.
- `CMP-R06` Flight occasionally varies through bounded gliding or small circling motions while preserving the speed and boundary rules of the core flying state.
- `CMP-R07` Halo pulses, wing particles or alert glow effects are subtle procedural vector effects, use no external assets and never obscure the face or biblical message.

**Stories:**
- `CMP-UC01` [P1] User sees the angel react expressively to presence and mouse interaction (CMP-R01, CMP-R02, CMP-R03, CMP-R04, CMP-R07)
  - Given enough updates pass, when the blink timer expires, then the eyes close briefly and reopen
  - Given the cursor approaches the angel, when rendering occurs, then the gaze biases toward the cursor
  - Given the user clicks the angel, when no drag is active, then a bounded wave reaction appears
  - Given the user drags and releases the angel high above the floor, when falling starts, then the surprised reaction and opened wings appear
- `CMP-UC02` [P1] User observes varied autonomous companion behavior instead of a repetitive cycle (CMP-R05, CMP-R06)
  - Given long observation, when sparse action timers expire, then sitting stretching or looking-around actions appear without breaking movement rules
  - Given a gliding or circling variation, when boundaries are reached, then the existing collision rules still apply

## alerts (ALT) - Configurable biblical alert content, presentation, filtering, quiet periods and reference access.
- **MessageTheme**: [, i, d, ,, l, a, b, e, l, ]
- **AlertPage**: [, m, e, s, s, a, g, e, _, i, d, ,, p, a, g, e, _, i, n, d, e, x, ,, t, e, x, t, ]
- **QuietHours**: [, e, n, a, b, l, e, d, ,, s, t, a, r, t, ,, e, n, d, ]
- **AlertFilter**: [, t, h, e, m, e, ,, t, r, a, n, s, l, a, t, i, o, n, _, m, o, d, e, ]
- States AlertPage: first -> next -> last
- States AlertFilter: all -> themed -> revelation-only -> all
- `ALT-R01` Message libraries support an optional theme field with the canonical themes vigilance, repentance, hope, preparation and fidelity; missing themes are treated as vigilance.
- `ALT-R02` The user can filter alerts by all themes, Revelation-only or one canonical theme, and invalid stored filters fall back to all themes.
- `ALT-R03` Message text may be up to 500 characters after the DSK-R07 schema change, and rendering splits long messages into deterministic pages of at most 160 characters.
- `ALT-R04` While a multi-page alert is visible, advancing or automatic paging preserves the biblical reference on every page.
- `ALT-R05` User-configured quiet hours suppress new alerts; any visible alert hides when quiet hours begin and the schedule resets when they end.
- `ALT-R06` The user can copy the current alert reference through a tray action; when no alert is visible the action is disabled.

**Stories:**
- `ALT-UC01` [P1] User receives biblical alerts with themed and readable long-form content (ALT-R01, ALT-R03, ALT-R04)
  - Given a message has no theme, when it is loaded, then it is treated as vigilance
  - Given a valid message longer than 160 characters, when it is rendered, then it is split into deterministic readable pages
  - Given any page of a long alert, when it is visible, then the biblical reference remains visible
- `ALT-UC02` [P2] User controls when and which biblical alerts appear (ALT-R02, ALT-R05, ALT-R06)
  - Given a theme filter is configured, when an alert is selected, then only matching messages are eligible
  - Given quiet hours begin, when an alert is visible, then it hides and no new alert starts
  - Given an alert is visible, when the user chooses copy reference in the tray, then the reference is copied

## integration (INT) - Desktop configuration, optional audio, platform backends, packaging and future window interaction.
- **AppConfig**: [, a, l, e, r, t, s, _, e, n, a, b, l, e, d, ,, i, d, l, e, _, t, h, r, e, s, h, o, l, d, _, m, s, ,, f, r, e, q, u, e, n, c, y, ,, q, u, i, e, t, _, h, o, u, r, s, ,, t, h, e, m, e, _, f, i, l, t, e, r, ,, s, o, u, n, d, _, e, n, a, b, l, e, d, ,, m, o, n, i, t, o, r, ]
- **AudioSettings**: [, e, n, a, b, l, e, d, ,, v, o, l, u, m, e, ]
- **MonitorSelection**: [, i, n, d, e, x, ,, p, r, i, m, a, r, y, ]
- **WindowPerch**: [, w, i, n, d, o, w, _, i, d, ,, x, ,, y, ,, w, i, d, t, h, ]
- States AppConfig: default -> user-configured
- States AudioSettings: disabled -> enabled -> disabled
- States WindowPerch: none -> perched -> released
- `INT-R01` Application configuration is stored as validated JSON at os.UserConfigDir()/vy-eangel/config.json; corrupt or invalid configuration falls back to documented defaults.
- `INT-R02` The tray exposes controls to enable or disable alerts, select idle thresholds of 30, 60 or 120 seconds and select sparse, normal or frequent recurrence without duplicating the existing download and exit actions.
- `INT-R03` The tray contains a test alert action that immediately previews the current alert configuration without waiting for real idle time.
- `INT-R04` Alert audio is disabled by default, uses embedded or generated audio data rather than external asset files and never plays when alerts are disabled.
- `INT-R05` When alert audio is enabled, a short trumpet cue plays once per newly visible alert at the configured volume and does not repeat continuously.
- `INT-R06` Linux idle monitoring supports a fallback X11/XScreenSaver or KDE-compatible provider when GNOME/Mutter is unavailable, while preserving the one-second polling and safe-degradation rules.
- `INT-R07` The user can select the monitor on which the pet appears; invalid or disconnected monitor selections fall back to the primary monitor.
- `INT-R08` Linux packaging provides a desktop entry and application icon, with optional user-controlled autostart disabled by default.
- `INT-R09` On X11, the pet may enumerate top-level window geometry only for positioning and perching, without reading window contents, input or secrets.
- `INT-R10` On X11, perched behavior keeps the pet attached to a suitable window top within bounded error and releases to falling when the geometry becomes unavailable or invalid.
- `INT-R11` Wayland window interaction is implemented only behind compositor-specific experimental backends and otherwise reports unsupported while preserving core pet behavior.
- `INT-R12` Diagnostic command-line flags support test-alert, exit-after, no-tray and no-perch for the current process only and never overwrite persistent configuration.
- `INT-R13` When the larger alert canvas becomes visible, the window origin is clamped inside current monitor bounds so the full alert canvas remains visible when the compositor permits positioning.
- `INT-R14` Windows packaging provides a zip archive containing the amd64 executable, with optional user-controlled autostart through the HKCU Run registry key disabled by default.
- `INT-R15` Clipboard copy uses platform-appropriate helpers, wl-copy or xclip on Linux and PowerShell Set-Clipboard on Windows, and unavailable helpers degrade non-fatally.

**Stories:**
- `INT-UC01` [P1] User configures and tests the pet through persistent tray-accessible settings (INT-R01, INT-R02, INT-R03)
  - Given no configuration file, when the app starts, then documented defaults are used
  - Given corrupt configuration JSON, when the app starts, then defaults are used without crashing
  - Given the tray settings, when the user changes alert frequency, then subsequent scheduling uses the new value
  - Given the tray test action, when selected, then an alert preview appears immediately
- `INT-UC02` [P2] User optionally enables restrained audio feedback (INT-R04, INT-R05)
  - Given default configuration, when an alert appears, then no audio plays
  - Given audio is enabled, when a new alert appears, then one short trumpet cue plays at configured volume
- `INT-UC03` [P2] User runs the pet reliably across Linux desktop setups (INT-R06, INT-R07, INT-R08)
  - Given GNOME/Mutter is unavailable but a supported fallback exists, when idle is queried, then the fallback provides idle time
  - Given a disconnected selected monitor, when the app starts, then it falls back to the primary monitor
  - Given installation packaging, when installed, then a desktop entry and icon are present while autostart remains disabled by default
- `INT-UC04` [P3] User sees the angel perch on application windows where the platform safely supports it (INT-R09, INT-R10, INT-R11)
  - Given X11 window geometry is available, when the pet perches, then only geometry metadata is used
  - Given the perch window geometry becomes invalid, when the next update runs, then the pet releases to falling
  - Given unsupported Wayland, when window interaction is requested, then the backend reports unsupported and the core pet continues
- `INT-UC05` [P3] Maintainer runs graphical smoke and diagnostics through command-line flags (INT-R12, INT-R13)
  - Given --test-alert, when the app starts, then an alert preview appears without waiting for idle time
  - Given --exit-after with a positive duration, when the duration elapses, then the app exits through the normal termination path
  - Given diagnostic flags, when the app exits, then persistent configuration is unchanged by the flags themselves
  - Given the pet is near the floor or right edge, when an alert appears, then the alert window origin is clamped so the full alert canvas fits the monitor

## browser (BRW) - Chrome and Firefox browser extension companion with overlay pet behavior, page reading, browser TTS and configurable AI summarization.
- **BrowserPet**: viewport_x, viewport_y, state, tick, visible
- **PageExtraction**: url, title, content_hash, text, extracted_at
- **Summary**: mode, text, takeaways, source_hash
- **TtsPlayback**: state, voice, rate, pitch, volume
- **AiProviderConfig**: provider, model, endpoint, key_storage, enabled
- **SitePreference**: origin, pet_enabled, processing_enabled
- States BrowserPet: hidden -> visible -> dragging -> visible | hidden
- States TtsPlayback: idle -> speaking -> paused -> speaking -> stopped -> idle
- States Summary: none -> extracting -> local-ready | ai-ready | failed
- `BRW-R01` The extension uses one Manifest V3 TypeScript codebase with browser-specific adaptation for Chrome and Firefox.
- `BRW-R02` The page overlay renders in an isolated shadow DOM canvas fixed to the viewport, never replaces or mutates page content and does not intercept page input outside visible pet or control surfaces.
- `BRW-R03` {'summary': 'Browser pet behavior preserves the desktop movements and reactions that are possible inside a viewport', 'parts': {'BRW-R03a': 'Browser movement supports flying, falling, walking, sleeping and dragging within viewport bounds.', 'BRW-R03b': 'Browser reactions support blinking, cursor gaze, wave on short click and surprised expression while dragging.', 'BRW-R03c': 'Browser alert scenes show the trumpet and unobstructed biblical balloon inside the viewport overlay.'}}
- `BRW-R04` Overlay injection is automatic only on normal http or https pages and is disabled on restricted schemes, browser-internal pages and user-blocked origins.
- `BRW-R05` Page extraction uses readability-style main article extraction and excludes script, style, noscript, iframe, input, textarea, select and contenteditable content.
- `BRW-R06` {'summary': 'Automatic page processing is bounded, idempotent and user-controllable', 'parts': {'BRW-R06a': 'When a readable page becomes visible, extraction runs automatically; hidden tabs defer processing until visible, and AI processing runs automatically only when a provider is configured and origin processing is enabled.', 'BRW-R06b': 'Automatic extraction and AI processing run at most once per URL plus content hash, with at most one concurrent automatic AI request per browser.'}}
- `BRW-R07` Without an AI provider, the local fallback summary is deterministic, extractive and limited to at most 5 sentences or 700 characters.
- `BRW-R08` {'summary': 'Narration uses browser speechSynthesis with complete playback voice language keyboard and panel controls', 'parts': {'BRW-R08a': 'Narration uses browser speechSynthesis with play, pause, resume and stop controls plus configurable voice, rate, pitch and volume.', 'BRW-R08b': 'Narration voice selection uses the detected page language when a matching browser voice exists, prefers natural or neural browser voices over robotic system voices, falls back to pt-BR otherwise and refreshes available voices when the browser loads them asynchronously.', 'BRW-R08c': 'Keyboard shortcuts toggle play pause and stop narration, and are ignored while the user is typing in editable fields.', 'BRW-R08d': 'The narration panel has a close button that hides it without stopping playback and a show button that reopens it.'}}
- `BRW-R09` Automatic narration starts only when the browser speech autoplay policy permits it; otherwise the summary displays an explicit listen action.
- `BRW-R10` AI settings support preset providers Gemini, Groq, OpenRouter, DeepSeek, OpenAI and Mistral, plus one custom OpenAI-compatible endpoint, each with configurable model.
- `BRW-R11` AI setup provides provider-specific key creation guidance, requires acknowledgement that extracted article text is sent to the selected provider before AI is enabled, and tests connection without exposing or logging the key.
- `BRW-R12` API keys are stored in browser local storage or sync storage only after explicit user choice and are never written to source code, logs, page DOM or page JavaScript context.
- `BRW-R13` {'summary': 'AI processing minimizes and disposes of page content safely', 'parts': {'BRW-R13a': 'AI requests contain only extracted article text capped at 12000 characters and never include form values, cookies, storage data, browsing history or page secrets.', 'BRW-R13b': 'Original extracted page text is discarded after processing; only URL, content hash, mode and validated summary data may be cached locally.'}}
- `BRW-R14` {'summary': 'AI responses and network failures are validated and degrade safely', 'parts': {'BRW-R14a': 'A valid AI result contains a summary of at most 1000 characters and 3 to 5 takeaways of at most 160 characters each, using the detected page language when confidence is sufficient.', 'BRW-R14b': 'AI requests use a 20 second timeout, at most one retry for network or 5xx failures and no retry for 4xx failures.', 'BRW-R14c': 'AI failure falls back to the local extractive summary and shows a non-sensitive error state.'}}
- `BRW-R15` {'summary': 'Browser controls are complete, accessible and protect processing state', 'parts': {'BRW-R15a': 'The browser action popup menu exposes pet visibility, read page, test alert, narration controls, per-origin processing control, confirmed clearing of cached processing data and access to the AI configuration settings.', 'BRW-R15b': 'AI options validate required provider, model, key storage choice and HTTPS endpoint format before saving, show per-field errors and block duplicate save or test submissions.', 'BRW-R15c': 'Popup, options and narration controls are keyboard accessible, labelled and meet WCAG 2.1 AA contrast.', 'BRW-R15d': 'AI connection tests and page processing expose loading, success, empty and non-sensitive error states.'}}

**Stories:**
- `BRW-UC01` [P1] User sees and interacts with the angel companion inside browser pages (BRW-R01, BRW-R02, BRW-R03, BRW-R04)
  - Given a normal https page, when it loads, then the angel overlay appears inside an isolated viewport canvas
  - Given a browser-internal or blocked page, when it loads, then no overlay is injected
  - Given the user drags the angel, when it is released, then browser movement resumes within viewport bounds
- `BRW-UC02` [P1] User receives an accessibility-oriented local page summary narrated by browser TTS without AI (BRW-R05, BRW-R06, BRW-R07, BRW-R08, BRW-R09)
  - Given no AI provider is configured, when a readable page is processed, then a deterministic extractive summary is produced locally
  - Given browser TTS permits speech, when narration starts, then the user can pause resume and stop it
  - Given browser speech requires a user gesture, when automatic narration is blocked, then an explicit listen action is shown
- `BRW-UC03` [P1] User configures an AI provider and automatically receives page summaries and takeaways (BRW-R10, BRW-R11, BRW-R12, BRW-R13, BRW-R14)
  - Given a supported provider and key, when the user tests the connection, then success or a non-sensitive error is shown without exposing the key
  - Given AI is configured, when a readable page is processed, then only capped article text is sent and validated summary plus takeaways are shown
  - Given the AI request fails, when processing completes, then the local summary remains available
- `BRW-UC04` [P2] User controls where and how the browser companion operates (BRW-R04, BRW-R15)
  - Given the popup, when the user disables an origin, then overlay and processing stop for that origin
  - Given the popup, when the user selects test alert, then the alert preview appears inside the current tab overlay

## tts (TTS) - Optional user-configured external neural TTS providers (OpenAI-compatible speech endpoints such as edge-tts proxies and official Azure Speech) for higher quality narration.
- **ExternalTtsConfig**: provider_kind, endpoint, region, voice, key_storage, enabled, consented
- **ExternalAudio**: mime_type, base64_data, duration
- States ExternalTtsConfig: unconfigured -> configured -> enabled | disabled
- `TTS-R01` External TTS is optional and disabled by default; browser speechSynthesis remains the default narration backend.
- `TTS-R02` {'summary': 'External TTS configuration supports both OpenAI-compatible speech endpoints and official Azure Speech', 'parts': {'TTS-R02a': 'OpenAI-compatible mode accepts an HTTPS endpoint, optional API key, model and voice name, posting input text and returning audio.', 'TTS-R02b': 'Azure Speech mode accepts a subscription key, region and voice name, posting SSML to the official regional endpoint and returning mp3 audio.', 'TTS-R02c': 'Configuration validates required fields and HTTPS endpoints per field before saving and blocks duplicate save or test submissions.'}}
- `TTS-R03` Before external TTS is enabled the user explicitly acknowledges that narration text is sent to the configured service, and keys are stored in browser local or sync storage only after explicit choice, never in page DOM or page JavaScript context.
- `TTS-R04` {'summary': 'External TTS requests are minimal safe and resilient', 'parts': {'TTS-R04a': 'External TTS requests contain only the narration text and never include page content beyond the validated summary, cookies, storage data or secrets.', 'TTS-R04b': 'External TTS requests run only in the background worker with a 20 second timeout, at most one retry for network or 5xx failures and no retry for 4xx failures.', 'TTS-R04c': 'External TTS failure falls back to browser speechSynthesis narration and shows a non-sensitive warning state.'}}
- `TTS-R05` When external TTS is enabled, play pause resume stop controls keyboard shortcuts and panel visibility keep working through the audio playback controller.
- `TTS-R06` A connection test action plays or validates a short sample without exposing or logging the key and reports success or a non-sensitive error.

**Stories:**
- `TTS-UC01` [P1] User configures an external neural TTS provider to hear natural voices such as Microsoft Francisca or Antonio (TTS-R01, TTS-R02, TTS-R03, TTS-R04, TTS-R05, TTS-R06)
  - Given external TTS is unconfigured, when a page is narrated, then browser speechSynthesis is used
  - Given a valid Azure or OpenAI-compatible configuration with consent, when narration starts, then natural external audio plays with working pause resume and stop
  - Given the external service fails, when narration starts, then browser speechSynthesis narrates instead and a non-sensitive warning is shown
  - Given the user has not acknowledged text sending, when saving enabled configuration, then validation blocks it with a per-field error

## menu (MNU) - In-window right-click context menu of the desktop pet with quick devotional and control actions.
- **ContextMenu**: open, focused_index, items
- **PauseState**: active, expires_at
- States ContextMenu: closed -> open -> closed
- States PauseState: inactive -> paused -> inactive
- `MNU-R01` Pressing the right mouse button without Ctrl toggles an in-window context menu drawn inside the pet window; opening the menu never closes the application and Ctrl plus right mouse button remains the direct exit shortcut.
- `MNU-R02` {'summary': 'The context menu is deterministic vector-rendered and operable by mouse and keyboard', 'parts': {'MNU-R02a': 'Menu items are rendered procedurally inside the pet window without external assets, using the same deterministic vector pipeline as the pet scenes.', 'MNU-R02b': 'Menu items are navigable with up and down arrow keys plus Enter to activate, and the focused item is visually highlighted.', 'MNU-R02c': 'Pressing Escape, clicking outside the menu or selecting an item closes the menu.', 'MNU-R02d': 'While the menu is open, autonomous pet physics pauses and resumes when the menu closes.'}}
- `MNU-R03` The context menu contains exactly these actions in the first increment: test alert now, copy last reference, pause alerts for 30 minutes, pet the angel, about and exit; exit uses the same shutdown path as Ctrl plus right mouse button.
- `MNU-R04` Selecting test alert now immediately shows a random eligible message through the standard alert path regardless of idle time, and the normal idle schedule resumes afterwards.
- `MNU-R05` {'summary': 'Alert vigilance can be paused for a bounded period', 'parts': {'MNU-R05a': 'Selecting pause alerts for 30 minutes suppresses new alerts for 30 minutes and the pause expires automatically without user intervention.', 'MNU-R05b': 'While paused, idle monitoring continues running and existing visible alerts are not forced to hide.', 'MNU-R05c': 'When the pause expires, the alert schedule resets as if the user had returned from activity.'}}
- `MNU-R06` Selecting copy last reference copies the reference of the most recently shown alert message through the platform clipboard helper; when no alert has been shown yet or the helper is unavailable, the action degrades non-fatally with visual feedback in the menu.
- `MNU-R07` Selecting pet the angel plays a bounded affection animation of at most 180 updates and then the previous behavior state resumes.
- `MNU-R08` Selecting about shows an in-window panel with application version and repository URL, dismissible with Escape or click.

**Stories:**
- `MNU-UC01` [P1] User opens the context menu and triggers quick actions (MNU-R01, MNU-R02, MNU-R02a, MNU-R02b, MNU-R02c, MNU-R02d, MNU-R03)
  - Given the angel is visible, when the user right clicks without Ctrl, then the context menu opens and the application keeps running
  - Given the menu is open, when the user presses Escape or clicks outside, then the menu closes and physics resumes
  - Given the menu is open, when the user navigates with arrow keys and presses Enter, then the highlighted action activates
  - Given the menu is open, when the user selects exit, then the application terminates through the standard shutdown path
- `MNU-UC02` [P1] User tests alerts, copies references and pauses vigilance from the menu (MNU-R04, MNU-R05, MNU-R05a, MNU-R05b, MNU-R05c, MNU-R06)
  - Given the menu is open, when the user selects test alert now, then an alert appears immediately regardless of idle time
  - Given alerts are paused, when 30 minutes elapse, then the pause expires automatically and the schedule resets
  - Given an alert was shown, when the user selects copy last reference, then the reference reaches the clipboard or the failure is non-fatal
- `MNU-UC03` [P2] User pets the angel and views the about panel (MNU-R07, MNU-R08)
  - Given the menu is open, when the user selects pet the angel, then a bounded affection animation plays and the previous behavior resumes
  - Given the menu is open, when the user selects about, then a panel shows version and repository URL until dismissed

## Non-functional
- `NF01` The application targets the Ebitengine default update cadence of 60 updates per second.
- `NF02` Runtime dependencies are pinned through go.mod and go.sum, and dependency vulnerability scanning is part of completion verification.
- `NF03` Graphics initialization failures are returned with their original cause.

## Assumptions (assumed, not confirmed)
- `A01` Single-user local desktop application with no login.
- `A02` The Wayland compositor may ignore window positioning or always-on-top requests.
- `A03` Version 1 does not interact with windows owned by other applications.
- `A04` Linux implementation is validated only on GNOME/Mutter; Windows and macOS idle and tray backends are out of scope for this increment.
- `A05` The fixed public message URL is not defined yet, so the tray download item remains visibly disabled until a future spec change configures it.
- `A06` The initial embedded biblical message library is written in pt-BR because the requesting user interacts in Portuguese.
- `A07` The user approved planning all proposed enhancements as a roadmap; detailed behavior may still be refined feature by feature before implementation.
- `A08` New interactive behavior remains local, privacy-preserving and does not capture global input.
- `A09` Browser pet behavior is reimplemented in TypeScript/Canvas because content-script integration is more reliable than embedding the Go/Ebitengine renderer.
- `A10` Automatic browser processing is desired after the feature is configured; article extraction still excludes form fields and browser storage.
- `A11` Browser speechSynthesis voices and autoplay behavior vary by browser and operating system.
- `A12` AI providers are user-configured, user-paid external services; provider availability and costs are outside the project.
- `A13` Browser extension activation is automatic on normal http/https pages except blocked origins; users can disable origins from the popup.
- `A14` The initial browser extension interface copy is pt-BR; it has no date, currency or locale-sensitive numeric formatting.
- `A15` Automatic browser processing is triggered when a readable tab becomes visible; hidden tabs defer processing to reduce unnecessary cost and data exposure.
- `A16` The first browser extension increment includes a manual alert preview but not automatic browser idle-triggered biblical alerts.

## Constraints
- **team**: 1 developer
- **budget_monthly**: R$ 0
- **infra_allowed**: ['local-linux-desktop', 'public-message-download', 'browser-extension-apis', 'user-configured-ai-provider-apis']
- **infra_forbidden**: ['self-hosted-cloud-infrastructure', 'edge-tts-proxy']

## Technical plan
- **language**: Go 1.27 toolchain with module target Go 1.25
- **graphics**: Ebitengine v2.10.7 vector and text rendering
- **desktop-linux**: fyne.io/systray v1.12.2 and github.com/godbus/dbus/v5 v5.2.4
- **tests**: Go standard testing package and net/http/httptest
- **build**: go test, go vet and go build
- **browser-extension**: strict TypeScript, Canvas 2D, WebExtensions Manifest V3, @mozilla/readability and browser speechSynthesis
- **browser-tests**: Vitest with mocked WebExtension, DOM, fetch and speechSynthesis APIs
- `D01` Use Ebitengine v2.10.7 for windowing, rendering and input
  - because: portable desktop graphics with transparent undecorated windows; latest stable dependency available
  - rejected: direct X11/xgb or compositor-specific Wayland layer-shell in v1
  - accepted_loss: window positioning and always-on-top are best-effort on Wayland
  - revisit_when: real interaction with third-party windows becomes in scope
- `D02` Keep pet behavior in a pure state machine independent from Ebiten so rules can be tested deterministically and future compositor backends can reuse it.
- `D03` Render the approved chibi angel procedurally with Ebitengine vector primitives and an embedded Go font instead of external sprite, image or font files.
- `D04` Treat window positioning, resizing, floating and drag movement as best-effort compositor operations rather than hard failure conditions.
- `D05` Use injectable random sources, clocks and explicit tick advancement in pure logic for deterministic tests.
- `D06` Read Linux idle time only from GNOME/Mutter IdleMonitor over session D-Bus, without capturing keystrokes, mouse movement, window contents or input events.
- `D07` Keep the alert scheduler independent from the movement state machine so biblical alerts overlay normal pet behavior without adding movement states.
- `D08` Use the normal and alert canvas dimensions defined by PET-R10 and request the larger canvas only while an alert is visible, reducing the transparent click interception area.
- `D09` Use fyne.io/systray v1.12.2 with RunWithExternalLoop for Linux tray integration
  - because: it supports the host StatusNotifier D-Bus interface without GTK and can coexist with the Ebitengine loop; CGO is already required by the desktop graphics stack
  - rejected: GTK AppIndicator integration or a hand-written StatusNotifier D-Bus implementation
  - accepted_loss: tray behavior is validated only on Linux in this increment
  - revisit_when: Windows or macOS tray backends enter scope
- `D10` Keep the fixed public message URL as an explicit empty constant until it is defined; the download menu item remains visible but disabled and performs no network request.
- `D11` Use versioned JSON message libraries with local cache fallback so invalid or unreachable downloads never destroy the working embedded library.
- `D12` Reimplement the browser companion in strict TypeScript with Canvas 2D instead of embedding the Go/Ebitengine renderer, because content-script isolation and browser packaging are simpler and safer.
- `D13` Use @mozilla/readability article extraction bundled with the extension so page processing works without a remote extraction service.
- `D14` Send AI requests only from the background service worker; content scripts provide extracted article text and never receive provider keys.
- `D15` Use browser speechSynthesis as the only narration backend in this increment and explicitly reject edge-tts or a self-hosted TTS proxy.
- `D16` Isolate each AI provider behind a narrow mockable HTTPS adapter using explicit endpoint, model, timeout and response validation rather than provider SDKs.
- `D17` Require an explicit local-or-sync storage choice before saving an API key; neither storage location is silently selected.
- `D18` Request broad http/https host access because the user chose automatic page processing, while excluding restricted schemes and exposing per-origin disable controls.
- `D19` Revisit D15 because natural neural voices are unavailable in Chrome speechSynthesis — optional external TTS is supported through narrow HTTPS adapters in the background worker, keeping browser speechSynthesis as default and fallback.
- `D20` Transfer external TTS audio to content scripts as base64 data URLs in extension messages rather than fetching remote audio from page context, keeping keys and endpoints inside the background worker.

## Data model
- **ContextMenu**: open: whether the in-window menu is visible, focused_index: keyboard-highlighted item index, items: ordered action labels and identifiers
- **PauseState**: active: whether alert vigilance is paused, expires_at: tick or timestamp when the pause ends automatically
- **ExternalTtsConfig**: provider_kind: openai-speech or azure-speech adapter selector, endpoint: HTTPS URL for OpenAI-compatible speech endpoints, region: Azure Speech region for official subscriptions, voice: neural voice name such as pt-BR-FranciscaNeural, key_storage: explicit browser local or sync storage choice, enabled: whether external narration replaces browser speechSynthesis, consented: explicit acknowledgement that narration text is sent to the service
- **ExternalAudio**: mime_type: audio mime type returned by the provider, base64_data: audio bytes encoded for extension message transfer, duration: playback duration in seconds when known
- **Pet**: x: float64 horizontal window position in pixels, y: float64 vertical window position in pixels, vx: float64 horizontal velocity in pixels per update, vy: float64 vertical velocity in pixels per update squared integration, state: enum flying falling walking sleeping dragging, tick: integer monotonic behavior tick
- **IdleStatus**: available: boolean whether the OS idle backend can be queried, idle_milliseconds: uint64 milliseconds since the last user input reported by the OS
- **Alert**: state: enum hidden visible, message_id: string identifier of the active biblical message, visible_until: timestamp when the current alert should hide, next_at: timestamp when the next idle alert may appear
- **Message**: id: string unique stable message identifier, text: string user-visible warning text, reference: string biblical reference label
- **TrayMenu**: download_enabled: boolean whether manual synchronization can be selected, exit_requested: boolean set after the user selects the tray exit item
- **MessageLibrary**: source: enum embedded cache downloaded, version: integer schema version currently fixed to 1, messages: list of validated Message entries
- **Reaction**: trigger: enum click drag release, state: enum inactive active, started_tick: integer behavior tick
- **CompanionAction**: kind: enum sitting stretching observing gliding circling, started_tick: integer behavior tick, duration: integer duration in updates
- **MessageTheme**: id: canonical theme identifier, label: user-visible theme label
- **AlertPage**: message_id: source message identifier, page_index: zero-based page number, text: page text up to 160 characters
- **QuietHours**: enabled: boolean whether suppression is active, start: local time when quiet period begins, end: local time when quiet period ends
- **AlertFilter**: theme: selected canonical theme or all, translation_mode: paraphrase or reference-focused display mode
- **AppConfig**: alerts_enabled: boolean whether idle alerts are enabled, idle_threshold_ms: integer 30000 60000 or 120000, frequency: enum sparse normal frequent, quiet_hours: configured quiet period, theme_filter: selected alert filter, sound_enabled: boolean default false, monitor: selected monitor index
- **AudioSettings**: enabled: boolean default false, volume: number from 0 to 1
- **MonitorSelection**: index: selected monitor index, primary: fallback monitor indicator
- **WindowPerch**: window_id: platform window identifier, x: horizontal geometry, y: vertical geometry, width: window width in pixels
- **Expression**: state: enum neutral blinking surprised serious yawning, started_tick: integer behavior tick when expression started, duration: integer duration in updates
- **BrowserPet**: viewport_x: horizontal position inside the viewport in pixels, viewport_y: vertical position inside the viewport in pixels, state: enum hidden visible flying falling walking sleeping dragging, tick: integer monotonic browser behavior tick, visible: boolean whether the overlay is currently shown
- **PageExtraction**: url: canonical page URL used for idempotency, title: extracted article or page title, content_hash: stable hash of extracted text, text: readability-style article text without form or script content, extracted_at: timestamp of extraction
- **Summary**: mode: enum local ai, text: validated summary text, takeaways: list of validated takeaway strings, source_hash: hash of the source extraction
- **TtsPlayback**: state: enum idle speaking paused stopped, voice: selected browser speech voice identifier, rate: numeric speech rate, pitch: numeric speech pitch, volume: numeric volume from 0 to 1
- **AiProviderConfig**: provider: enum gemini groq openrouter deepseek openai mistral custom, model: provider model identifier, endpoint: HTTPS endpoint or preset identifier, key_storage: enum local sync, enabled: boolean whether automatic AI processing is active
- **SitePreference**: origin: normalized http or https origin, pet_enabled: boolean whether overlay injection is allowed, processing_enabled: boolean whether extraction and summarization are allowed

## Contracts
- Contract `desktop-window`: transparent screen window -> PET-R01, PET-R02, PET-R06, PET-R08, PET-R09, PET-R12
- Contract `autonomous-behavior`: state machine behavior -> PET-R03, PET-R04, PET-R05, PET-R07, PET-R13, PET-R14
- Contract `vector-rendering`: procedural chibi scene graph -> PET-R10, PET-R11, PET-R15
- Contract `idle-alerts`: Linux idle status -> alert scheduler -> biblical balloon -> DSK-R01, DSK-R02, DSK-R03, DSK-R04, DSK-R05, DSK-R06
- Contract `message-library`: embedded or cached JSON messages -> validation -> active library -> DSK-R07
- Contract `tray-menu`: Linux tray icon -> download disabled state and exit request -> DSK-R08, DSK-R09, DSK-R10, DSK-R11
- Contract `message-sync`: manual HTTPS download -> validation -> cache -> active library -> DSK-R12, DSK-R13
- Contract `companion-reactions`: cursor and mouse input -> deterministic expression/reaction overlay -> CMP-R01, CMP-R02, CMP-R03, CMP-R04, CMP-R07
- Contract `alert-customization`: validated message themes and configuration -> filtered paginated alerts -> ALT-R01, ALT-R02, ALT-R03, ALT-R04, ALT-R05, ALT-R06
- Contract `desktop-integration`: persistent config -> tray controls platform backends packaging and window interaction -> INT-R01, INT-R02, INT-R03, INT-R04, INT-R05, INT-R06, INT-R07, INT-R08, INT-R09, INT-R10, INT-R11
- Contract `browser-overlay`: content script -> isolated shadow DOM Canvas 2D viewport overlay -> BRW-R01, BRW-R02, BRW-R03, BRW-R04
- Contract `page-reading`: content script DOM extraction -> idempotent local summary -> BRW-R05, BRW-R06, BRW-R07
- Contract `browser-tts`: validated summary -> browser speechSynthesis controls -> BRW-R08, BRW-R09
- Contract `ai-summary`: extracted article text -> background provider adapter -> validated summary and takeaways -> BRW-R10, BRW-R11, BRW-R12, BRW-R13, BRW-R14
- Contract `browser-popup`: browser action -> overlay processing narration and per-origin controls -> BRW-R15

## Tasks (dependency order; MVP = P1)
- [x] `T01` Set up Go module with pinned Ebitengine dependency (setup, -)
- [x] `T02` Build validated in-memory angel sprites (PET-UC01, P1) **MVP** after T01
- [x] `T03` Implement deterministic flying movement and edge collision (PET-UC01, P1) **MVP** after T02
- [x] `T04` Implement falling walking and sleeping behavior (PET-UC03, P1) **MVP** after T03
- [x] `T05` Implement drag release close interaction and compositor fallback (PET-UC02, P1) **MVP** after T04
- [x] `T06` Implement right-click exit and final Ebiten integration (PET-UC04, P1) **MVP** after T05
- [x] `T07` Implement autonomous flight falling cycle and cruising ascent (PET-UC03, P1) **MVP** after T06
- [x] `T08` Replace pixel sprites with deterministic chibi vector rendering (PET-UC05, P1) **MVP** after T07
- [x] `T09` Implement GNOME Mutter idle monitoring with safe fallback (DSK-UC01, P1) **MVP** after T08
- [x] `T10` Implement embedded validated biblical message library (DSK-UC02, P1) **MVP** after T09
- [x] `T11` Implement alert scheduler and trumpet balloon integration (DSK-UC01, P1) **MVP** after T10
- [x] `T12` Implement Linux tray icon with disabled download item and exit (DSK-UC03, P2) after T11
- [x] `T13` Implement manual message sync client and validated cache (DSK-UC04, P2) after T12
- [x] `T14` Implement blinking cursor gaze and subtle vector effects (CMP-UC01, P1) **MVP** after T08
- [x] `T15` Implement click wave drag surprise and release reactions (CMP-UC01, P1) **MVP** after T14
- [x] `T16` Implement sparse autonomous actions and flight variations (CMP-UC02, P1) **MVP** after T15
- [x] `T17` Extend message schema with themes and paginated long alerts (ALT-UC01, P1) **MVP** after T16
- [x] `T18` Implement alert theme filtering quiet hours and reference copying (ALT-UC02, P2) after T17
- [x] `T19` Implement validated persistent application configuration (INT-UC01, P1) **MVP** after T17
- [x] `T20` Implement tray settings and immediate alert preview (INT-UC01, P1) **MVP** after T19
- [x] `T21` Implement optional embedded trumpet alert audio (INT-UC02, P2) after T20
- [x] `T22` Implement fallback idle providers and monitor selection (INT-UC03, P2) after T20
- [x] `T23` Add Linux desktop packaging icon and optional autostart (INT-UC03, P2) after T22
- [x] `T24` Implement X11 window geometry perching (INT-UC04, P3) after T23
- [x] `T25` Add experimental Wayland window interaction backend abstraction (INT-UC04, P3) after T24
- [x] `T26` Add diagnostic command-line flags for graphical smoke tests (INT-UC05, P3) [parallel] after T25
- [x] `T27` Clamp expanded alert window inside monitor bounds (INT-UC05, P3) [parallel] after T25
- [x] `T28` Require Ctrl for direct right-click termination (PET-UC04, P1) **MVP**
- [x] `T29` Scaffold cross-browser Manifest V3 TypeScript extension (BRW-UC01, P1) **MVP**
- [x] `T30` Implement browser pet movements reactions and injection policy (BRW-UC01, P1) **MVP** [parallel] after T29
- [x] `T31` Implement readability extraction idempotency and local fallback summary (BRW-UC02, P1) **MVP** [parallel] after T29
- [x] `T32` Implement browser speechSynthesis narration and autoplay fallback (BRW-UC02, P1) **MVP** after T31
- [x] `T33` Implement browser action popup and per-origin controls (BRW-UC04, P2) after T30, T31
- [x] `T34` Implement AI provider configuration help and explicit key storage (BRW-UC03, P1) **MVP** after T29
- [x] `T35` Implement background AI summarization validation retry and fallback (BRW-UC03, P1) **MVP** after T31, T32, T34
- [x] `T36` Implement narration language detection keyboard shortcuts and panel visibility controls (BRW-UC02, P1) **MVP** [parallel] after T32
- [x] `T37` Implement external TTS provider configuration validation consent and storage (TTS-UC01, P1) **MVP** [parallel] after T34
- [x] `T38` Implement background external TTS audio client timeout retry and test action (TTS-UC01, P1) **MVP** after T37
- [x] `T39` Implement external audio playback controller fallback and narration integration (TTS-UC01, P1) **MVP** after T38
- [x] `T40` Implement Windows GetLastInputInfo idle backend and enable Windows tray (DSK-UC03, P2)
- [x] `T41` Implement Windows clipboard helper and registry autostart (DSK-UC03, P2) [parallel]
- [x] `T42` Add Windows zip packaging target and documentation (DSK-UC03, P2) after T40, T41
- [ ] `T43` Render and operate the in-window context menu (MNU-UC01, P1) **MVP**
- [ ] `T44` Wire menu actions for alert test copy reference and pause (MNU-UC02, P1) **MVP** after T43
- [ ] `T45` Add petting affection animation and about panel (MNU-UC03, P2) after T43

## Changelog (features)
- `001-autonomous-flight-cycle` [done] Add the missing autonomous flight-to-fall cycle and cruising ascent already approved in the design. (adds: PET-R13, PET-R14)
- `002-chibi-biblical-alerts` [done] Replace blocky pixel art with the approved chibi vector angel and add GNOME idle-triggered biblical warning alerts with a trumpet scene. (adds: PET-R15, DSK-R01, DSK-R02, DSK-R03, DSK-R04, DSK-R05, DSK-R06, DSK-R07; changes: PET-R10, PET-R11)
- `003-tray-message-sync` [done] Add a Linux tray icon with exit control and a disabled manual message-download item until the fixed public URL is defined. (adds: DSK-R08, DSK-R09, DSK-R10, DSK-R11, DSK-R12, DSK-R13, DSK-R14)
- `004-companion-expressions-interactions` [done] Add blinking, cursor gaze, click wave, drag surprise, release reactions and subtle procedural visual effects. (adds: CMP-R01, CMP-R02, CMP-R03, CMP-R04, CMP-R07)
- `005-autonomous-companion-variation` [done] Add sparse sitting stretching looking-around actions plus bounded gliding and circling flight variation. (adds: CMP-R05, CMP-R06)
- `006-alert-content-customization` [done] Add message themes, long-message pagination, theme filters, quiet hours and reference copying. (adds: ALT-R01, ALT-R02, ALT-R03, ALT-R04, ALT-R05, ALT-R06; changes: DSK-R07a)
- `007-tray-configuration` [done] Add persistent configuration, tray alert controls, frequency and threshold settings, and an immediate test alert action. (adds: INT-R01, INT-R02, INT-R03; changes: DSK-R03, DSK-R05, DSK-R09)
- `008-optional-alert-audio` [done] Add embedded disabled-by-default short trumpet audio with configurable volume for newly visible alerts. (adds: INT-R04, INT-R05)
- `009-platform-packaging-window-interaction` [done] Add fallback idle providers, monitor selection, Linux packaging, optional autostart, X11 window perching and Wayland backend abstraction. (adds: INT-R06, INT-R07, INT-R08, INT-R09, INT-R10, INT-R11)
- `010-cli-diagnostics` [done] Add diagnostic command-line flags and clamp the expanded alert window inside monitor bounds. (adds: INT-R12, INT-R13)
- `011-intentional-exit-shortcut` [done] Require Ctrl plus right click for direct mouse termination so accidental right clicks do not close the pet. (changes: PET-R08)
- `012-browser-ai-companion` [done] Add a Chrome/Firefox browser companion with overlay pet behavior, automatic readability-style page processing, browser TTS accessibility narration and optional user-configured AI summaries. (adds: BRW-R01, BRW-R02, BRW-R03, BRW-R03a, BRW-R03b, BRW-R03c, BRW-R04, BRW-R05, BRW-R06, BRW-R06a, BRW-R06b, BRW-R07, BRW-R08, BRW-R09, BRW-R10, BRW-R11, BRW-R12, BRW-R13, BRW-R13a, BRW-R13b, BRW-R14, BRW-R14a, BRW-R14b, BRW-R14c, BRW-R15, BRW-R15a, BRW-R15b, BRW-R15c, BRW-R15d, BRW-R08a, BRW-R08b, BRW-R08c, BRW-R08d)
- `013-external-tts` [done] Add optional user-configured external neural TTS (OpenAI-compatible endpoints and official Azure Speech) with mandatory consent, background-only requests and browser speechSynthesis fallback. (adds: TTS-R01, TTS-R02, TTS-R02a, TTS-R02b, TTS-R02c, TTS-R03, TTS-R04, TTS-R04a, TTS-R04b, TTS-R04c, TTS-R05, TTS-R06)
- `014-windows-support` [done] Add Windows support with GetLastInputInfo idle monitoring, native systray, PowerShell clipboard helper, registry Run-key autostart and zip packaging. (adds: DSK-R15, INT-R14, INT-R15; changes: DSK-R08, DSK-R14)
- `015-pet-context-menu` [draft] Right-click context menu drawn inside the pet window with quick actions — test alert, copy reference, pause vigilance 30 minutes, pet the angel, about panel and exit — operable by mouse and keyboard. (adds: MNU-R01, MNU-R02, MNU-R03, MNU-R04, MNU-R05, MNU-R06, MNU-R07, MNU-R08)

---
Gate status: OK
