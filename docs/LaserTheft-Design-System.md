# LaserTheft Design System

**Version 1.0** · The hub dashboard and every screen of the LaserTheft laser game

LaserTheft turns any room into a heist. Players sneak past sweeping laser turrets, and the hub keeps score, sounds the alarm and runs the game. The interface should feel like a **security control room seen through a thief's eyes**: dark, precise and calm until a beam breaks.

---

## 1. Design principles

1. **Dark by default.** Players use the app in dim, hazy rooms. A bright screen ruins the atmosphere and their night vision, so there is no light theme for gameplay.
2. **Red means one thing.** Red is reserved for a broken beam, an alarm or a failure. It never decorates.
3. **The turret and the screen speak the same language.** UI state colours match the turret LED colours: red for boot or failure, blue for calibrating, green for armed.
4. **Data looks like data.** Live numbers (angles, distances, voltages, timers) are always set in monospace so they don't jump around as they change.
5. **Calm until it isn't.** Motion is slow and quiet (the beam sweep) during play and sudden only when the alarm goes off.
6. **Glanceable.** Players check the screen mid-game, so the state of the system must be readable in under a second, at arm's length.

---

## 2. Logo

### Wordmark

The wordmark is set in **Rajdhani Bold (700)**, uppercase, with **0.04 em** letter spacing.

| Part | Colour | Token |
|---|---|---|
| **LASER** | Cyan `#22D3EE` | `--lt-cyan-400` |
| **THEFT** | Amber `#F5A524` | `--lt-amber-400` |

The two words sit together with no space: **LASER**THEFT.

### Logomark

A rounded square in `--lt-ink-800` with a thin cyan beam crossing it diagonally and a small amber dot where the beam hits. Use it for the app icon, the favicon and small spaces where the full wordmark doesn't fit.

### Rules

- **Clear space:** keep at least the height of the letter "L" free on every side.
- **Minimum size:** 96 px wide for the wordmark, 24 px for the logomark.
- **Backgrounds:** use it on `--lt-ink-900` or darker. On light backgrounds (print, packaging), switch cyan to `--lt-cyan-700` and amber to `--lt-amber-600` so both stay readable.
- **Don't** recolour the words, swap the colours, add glow or shadow, stretch it, or set it in another font.
- Rajdhani is used **only in the logo**. Interface text uses Space Grotesk and Space Mono.

---

## 3. Colour

### 3.1 Ink (neutrals)

Blue-tinted near-blacks that make cyan and amber look luminous.

| Token | Hex | Use |
|---|---|---|
| `--lt-ink-950` | `#07090C` | Deepest background, alarm overlay base |
| `--lt-ink-900` | `#0B0F14` | **Page background** |
| `--lt-ink-850` | `#11161D` | Sunken areas, input fields |
| `--lt-ink-800` | `#151B23` | **Cards and surfaces** |
| `--lt-ink-750` | `#1C232D` | Raised surfaces, hover |
| `--lt-ink-700` | `#242D39` | Pressed, selected rows |
| `--lt-ink-600` | `#2F3946` | **Borders** |
| `--lt-ink-500` | `#4A5563` | Strong borders, disabled icons |
| `--lt-ink-400` | `#6E7A88` | Offline state, placeholders |
| `--lt-ink-300` | `#8B949E` | **Secondary text** |
| `--lt-ink-200` | `#B7C0CA` | Tertiary emphasis |
| `--lt-ink-100` | `#E6EDF3` | **Primary text** |
| `--lt-ink-50`  | `#F5F8FB` | Highest emphasis (rare) |

### 3.2 Primary: cyan ("Laser")

The brand's main colour and the colour of every primary action.

| 50 | 100 | 200 | 300 | **400** | 500 | 600 | 700 | 800 | 900 |
|---|---|---|---|---|---|---|---|---|---|
| `#ECFEFF` | `#CFFAFE` | `#A5F3FC` | `#67E8F9` | **`#22D3EE`** | `#06B6D4` | `#0891B2` | `#0E7490` | `#155E75` | `#164E63` |

- **400** is the brand cyan: primary buttons, links, active tabs, focus rings, the sweep beam.
- **300** is the hover state on dark backgrounds.
- **900 at 40 % opacity** is the tinted background behind selected items.

### 3.3 Secondary: amber ("Theft")

Attention without alarm: warnings, countdowns, the player's objective.

| 50 | 100 | 200 | 300 | **400** | 500 | 600 | 700 | 800 | 900 |
|---|---|---|---|---|---|---|---|---|---|
| `#FFF8EB` | `#FEEBC8` | `#FDD28A` | `#FBBD4F` | **`#F5A524`** | `#E08A0B` | `#B86B07` | `#8F510B` | `#6B3D0E` | `#4A2A0B` |

### 3.4 State colours

Each state always comes with an icon and a word, never colour alone.

| State | Token | Hex | Turret LED | Icon (Tabler) |
|---|---|---|---|---|
| **Armed / ready** | `--lt-armed` | `#22C55E` | Green | `shield-check` |
| **Calibrating / connecting** | `--lt-calibrating` | `#6366F1` | Blue | `radar` |
| **Warning** (low battery, drift) | `--lt-warning` | `#F5A524` | — | `alert-triangle` |
| **Tripped / alarm / failed** | `--lt-tripped` | `#EF4444` | Red | `alarm` |
| **Offline / disarmed** | `--lt-offline` | `#6E7A88` | Off | `plug-connected-x` |

The calibrating colour is indigo rather than pure blue so it can't be confused with the primary cyan.

For tinted backgrounds, use the state colour at **12 %** opacity with a border at **40 %**.

### 3.5 Contrast

| Pair | Ratio | Passes |
|---|---|---|
| Ink 100 on Ink 900 | 16.3 : 1 | AAA |
| Ink 300 on Ink 900 | 6.2 : 1 | AA |
| Cyan 400 on Ink 900 | 10.6 : 1 | AAA |
| Amber 400 on Ink 900 | 9.4 : 1 | AAA |
| Red on Ink 900 | 5.1 : 1 | AA |
| Ink 900 on Cyan 400 (button label) | 10.6 : 1 | AAA |

---

## 4. Typography

| Role | Font | Notes |
|---|---|---|
| Logo | **Rajdhani** 700 | Logo only |
| Headings, labels, body, buttons | **Space Grotesk** 400 / 500 / 700 | The interface voice |
| Live data, timers, codes, eyebrows | **Space Mono** 400 / 700 | Fixed-width digits |

Fonts: [Rajdhani](https://fonts.google.com/specimen/Rajdhani) · [Space Grotesk](https://fonts.google.com/specimen/Space+Grotesk) · [Space Mono](https://fonts.google.com/specimen/Space+Mono). All are free under the SIL Open Font License. **Host the font files on the hub (Raspberry Pi)**, since the game network has no internet.

### Type scale

| Token | Font | Size / line height | Weight | Use |
|---|---|---|---|---|
| `display` | Space Grotesk | 40 / 44 | 500 | Alarm takeover, game result |
| `h1` | Space Grotesk | 28 / 34 | 500 | Screen titles |
| `h2` | Space Grotesk | 22 / 28 | 500 | Section titles |
| `h3` | Space Grotesk | 18 / 24 | 500 | Card titles |
| `body` | Space Grotesk | 16 / 24 | 400 | Default text |
| `small` | Space Grotesk | 14 / 20 | 400 | Secondary text |
| `caption` | Space Grotesk | 12 / 16 | 400 | Hints, footnotes |
| `eyebrow` | Space Mono | 11 / 16, +0.12 em, uppercase | 400 | Labels above values, section tags |
| `data` | Space Mono | 14 / 20 | 400 | Angles, distances, voltages |
| `data-lg` | Space Mono | 24 / 28 | 700 | Stat tiles |
| `timer` | Space Mono | 48 / 52 | 700 | Countdown |

Headings use −0.01 em letter spacing. Body text never goes below 14 px on phones.

---

## 5. Layout, spacing and shape

### Spacing (4 px base)

| Token | px | | Token | px |
|---|---|---|---|---|
| `--lt-space-1` | 4 | | `--lt-space-6` | 24 |
| `--lt-space-2` | 8 | | `--lt-space-8` | 32 |
| `--lt-space-3` | 12 | | `--lt-space-10` | 40 |
| `--lt-space-4` | 16 | | `--lt-space-12` | 48 |
| `--lt-space-5` | 20 | | `--lt-space-16` | 64 |

### Grid and breakpoints

- **Mobile first.** Designed for a 360–430 px phone with 16 px side margins.
- **Tablet (≥ 768 px):** two-column turret grid, 24 px margins.
- **Desktop / wall display (≥ 1200 px):** max content width 1200 px, three or four turret columns, radar view docked on the side.
- Minimum tap target: **48 × 48 px** (players tap mid-game, in the dark, in a hurry).

### Radius

| Token | px | Use |
|---|---|---|
| `--lt-radius-sm` | 6 | Badges, small chips |
| `--lt-radius-md` | 10 | Buttons, inputs |
| `--lt-radius-lg` | 14 | Cards |
| `--lt-radius-xl` | 20 | Sheets, dialogs |
| `--lt-radius-full` | 999 | Pills, toggles |

### Elevation

LaserTheft uses **borders and tone, not shadows**. Each level is one step lighter ink with a 1 px `--lt-ink-600` border. A real shadow is used only under dialogs and sheets: `0 24px 48px rgba(0,0,0,0.5)`.

---

## 6. Iconography

- **Library:** [Tabler Icons](https://tabler.io/icons), outline style, 1.75 px stroke.
- **Sizes:** 16 px inline, 20 px in buttons and rows, 24 px in navigation.
- Icons inherit the colour of their text.
- Key icons: `radar` (turret), `shield-check` (armed), `shield-off` (disarmed), `alarm` (tripped), `battery-2` / `battery-1` (battery), `wifi` (signal), `target` (calibrate), `player-play` (start game), `settings`.

---

## 7. Motion

| Token | Duration | Easing | Use |
|---|---|---|---|
| `--lt-dur-fast` | 120 ms | ease-out | Hover, press |
| `--lt-dur-base` | 200 ms | cubic-bezier(.2,.8,.2,1) | Toggles, expanding |
| `--lt-dur-slow` | 320 ms | cubic-bezier(.2,.8,.2,1) | Sheets, screen changes |
| Sweep | Matches the real turret | ease-in-out, alternate | Radar beam |
| Alarm pulse | 600 ms | steps / linear | Tripped state, once per second |

- The **radar beam** mirrors each turret's real sweep speed, so the screen and the room move together.
- The **alarm** is the only sudden motion: an instant red takeover with a pulsing border.
- Respect **reduced motion**: stop the sweep animation and replace the pulse with a static red border.

---

## 8. Components

### 8.1 Buttons

| Variant | Background | Text | Border | Use |
|---|---|---|---|---|
| **Primary** | Cyan 400 | Ink 900 | — | The main action on a screen (max one) |
| **Secondary** | Transparent | Cyan 400 | Cyan 400 at 50 % | Alternative actions |
| **Ghost** | Transparent | Ink 100 | — | Low-emphasis actions, toolbars |
| **Warning** | Amber 400 | Ink 900 | — | Actions that need attention (recalibrate) |
| **Danger** | Red at 14 % | Red | Red at 50 % | Destructive (remove turret, reset) |
| **Arm (hero)** | Ink 800 | Ink 100 | 2 px state colour | The big arm / disarm control |

- **Sizes:** Small 36 px, Medium 44 px, Large 56 px tall. Medium is default; Large for the main action at the bottom of a screen.
- **States:** hover (one step lighter), pressed (scale 0.98, one step darker), focus (2 px cyan ring with a 2 px ink gap), disabled (Ink 700 background, Ink 400 text), loading (spinner replaces the icon, label stays).
- Labels are verbs: "Arm system", "Start heist", "Recalibrate". Sentence case.

### 8.2 Status badge

A pill with a dot or icon and a label: `Armed`, `Calibrating`, `Low battery`, `Tripped`, `Offline`. State colour text on a 12 % tinted background with a 40 % border. The calibrating dot pulses; the tripped badge blinks with the alarm.

### 8.3 Turret card

The core component of the dashboard.

- **Header:** turret name (`h3`), status badge on the right.
- **Data row:** current angle, last distance and battery, in `data` style with `eyebrow` labels.
- **Mini sweep:** a small arc showing the 100° range and the beam's current position.
- **States:** armed (green left edge), warning (amber border), tripped (red tinted background, red border, pulsing), offline (50 % opacity, "Last seen 2 min ago").
- Tap opens the turret detail screen.

### 8.4 Radar view

A top-down map of the room with each turret drawn as a 100° wedge and an animated beam. Armed wedges are cyan at 10 %, a tripped wedge turns red. Used on the dashboard (tablet and up) and on the game-master screen.

### 8.5 Timer

Space Mono 700 at 48 px, cyan while running, amber under 30 seconds, red at zero. An eyebrow label sits above ("Time to vault").

### 8.6 Stat tile

An eyebrow label, a `data-lg` value and an optional unit or change indicator. Used for "Beams broken", "Players caught", "Best time".

### 8.7 Battery indicator

A 4-segment bar with the voltage in `data` text. Green above 7.4 V, amber 6.8–7.4 V, red below 6.8 V (2S pack).

### 8.8 Signal indicator

Three bars showing Wi-Fi strength to the hub, plus the last heartbeat time.

### 8.9 Form controls

- **Text input:** Ink 850 background, 1 px Ink 600 border, 44 px tall, cyan border on focus. The label sits above in `small` Ink 300; errors show below in red with an icon.
- **Slider:** 4 px Ink 600 track, cyan filled part, 20 px cyan thumb, value shown in Space Mono next to the label. Used for sweep speed, pause interval and difficulty.
- **Toggle:** 44 × 26 px pill, Ink 600 off, cyan on, white knob.
- **Segmented control:** for difficulty (Rookie · Pro · Mastermind). Selected segment is Ink 700 with cyan text.
- **Select:** styled like the text input with a chevron.

### 8.10 Alerts and feedback

- **Alarm takeover:** when a beam breaks during a game, the whole screen turns red-tinted with a pulsing border, a `display` heading ("Beam broken"), the turret and angle in Space Mono, and one action ("Reset alarm"). It plays the siren sound and vibrates the phone.
- **Banner:** full-width message at the top of a screen, tinted in the state colour, with an icon, one line of text and an optional action.
- **Toast:** short confirmation at the bottom ("T3 recalibrated"), disappears after 3 seconds.
- **Dialog:** for confirming destructive actions. Ink 800, radius xl, one primary and one ghost button.

### 8.11 Navigation

- **Top app bar:** logo or screen title on the left, system status pill on the right.
- **Bottom tab bar (phone):** Dashboard · Turrets · Game · Settings. Active tab is cyan with a 2 px cyan bar on top.
- **Side rail (tablet and desktop):** the same four items, vertically.

### 8.12 Lists

Rows are 56 px tall with a leading icon, a title, secondary text and a trailing value or chevron. Rows are separated by 1 px Ink 600 dividers, not cards.

### 8.13 Empty states and setup

A centred icon, a one-line heading and a short explanation with one action. Example: "No turrets yet · Switch on a turret and it will appear here."

---

## 9. Page patterns

1. **Dashboard:** app bar → system arm control → timer (during a game) → turret cards → stats. On tablet and up, the radar view sits beside the cards.
2. **Turret detail:** name and status → live radar wedge → data (angle, distance, battery, signal) → settings (sweep speed, pause, start angle, enabled) → actions (recalibrate, identify (blinks the LED), remove).
3. **Setup and calibration flow:** a stepper showing the turret's boot steps, matching the LED: *Connecting* (red blink) → *Registered, ID assigned* (blue) → *Calibrating, sweep 1–3* (blue, progress) → *Ready* (laser on) or *Calibration failed* with a retry button.
4. **Game setup:** difficulty, time limit, number of lives, which turrets take part, "Start heist".
5. **Alarm takeover:** see 8.10.
6. **Game result:** `display` heading ("Vault cracked" or "Caught"), time, beams broken and a replay button.

---

## 10. Voice and copy

Short, confident, slightly cinematic, never silly. Use the heist vocabulary for the game and plain words for technical things.

| Instead of | Write |
|---|---|
| "Sensor 3 detected an obstruction" | "Beam broken · T3 at 027°" |
| "Device configuration failed" | "Calibration failed. Clear the beam's path and try again." |
| "Start" | "Start heist" |
| "Battery level critical" | "T2 battery low · 6.7 V" |
| "Success!" | "T3 recalibrated" |

Sentence case everywhere except eyebrow labels, which are uppercase Space Mono.

---

## 11. Accessibility

- Every state has a colour **and** an icon **and** a word.
- Minimum contrast AA for all text; most pairs pass AAA (see 3.5).
- 48 px minimum tap targets.
- The alarm uses three channels: colour, sound and vibration.
- Honour `prefers-reduced-motion` (see 7).
- Live regions announce state changes ("T4 tripped") for screen readers.

---

## 12. Design tokens (CSS)

```css
:root {
  /* Ink */
  --lt-ink-950:#07090C; --lt-ink-900:#0B0F14; --lt-ink-850:#11161D;
  --lt-ink-800:#151B23; --lt-ink-750:#1C232D; --lt-ink-700:#242D39;
  --lt-ink-600:#2F3946; --lt-ink-500:#4A5563; --lt-ink-400:#6E7A88;
  --lt-ink-300:#8B949E; --lt-ink-200:#B7C0CA; --lt-ink-100:#E6EDF3;
  --lt-ink-50:#F5F8FB;

  /* Cyan (primary) */
  --lt-cyan-50:#ECFEFF; --lt-cyan-100:#CFFAFE; --lt-cyan-200:#A5F3FC;
  --lt-cyan-300:#67E8F9; --lt-cyan-400:#22D3EE; --lt-cyan-500:#06B6D4;
  --lt-cyan-600:#0891B2; --lt-cyan-700:#0E7490; --lt-cyan-800:#155E75;
  --lt-cyan-900:#164E63;

  /* Amber (secondary) */
  --lt-amber-50:#FFF8EB; --lt-amber-100:#FEEBC8; --lt-amber-200:#FDD28A;
  --lt-amber-300:#FBBD4F; --lt-amber-400:#F5A524; --lt-amber-500:#E08A0B;
  --lt-amber-600:#B86B07; --lt-amber-700:#8F510B; --lt-amber-800:#6B3D0E;
  --lt-amber-900:#4A2A0B;

  /* States */
  --lt-armed:#22C55E; --lt-calibrating:#6366F1; --lt-warning:#F5A524;
  --lt-tripped:#EF4444; --lt-offline:#6E7A88;

  /* Semantic aliases */
  --lt-bg:var(--lt-ink-900); --lt-surface:var(--lt-ink-800);
  --lt-surface-raised:var(--lt-ink-750); --lt-field:var(--lt-ink-850);
  --lt-border:var(--lt-ink-600); --lt-text:var(--lt-ink-100);
  --lt-text-muted:var(--lt-ink-300); --lt-primary:var(--lt-cyan-400);
  --lt-primary-hover:var(--lt-cyan-300); --lt-secondary:var(--lt-amber-400);
  --lt-on-primary:var(--lt-ink-900);

  /* Type */
  --lt-font-logo:'Rajdhani', sans-serif;
  --lt-font-ui:'Space Grotesk', system-ui, sans-serif;
  --lt-font-data:'Space Mono', ui-monospace, monospace;

  /* Space */
  --lt-space-1:4px; --lt-space-2:8px; --lt-space-3:12px; --lt-space-4:16px;
  --lt-space-5:20px; --lt-space-6:24px; --lt-space-8:32px; --lt-space-10:40px;
  --lt-space-12:48px; --lt-space-16:64px;

  /* Radius */
  --lt-radius-sm:6px; --lt-radius-md:10px; --lt-radius-lg:14px;
  --lt-radius-xl:20px; --lt-radius-full:999px;

  /* Motion */
  --lt-dur-fast:120ms; --lt-dur-base:200ms; --lt-dur-slow:320ms;
  --lt-ease:cubic-bezier(.2,.8,.2,1);
}
```
