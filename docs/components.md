# Component lists

## Per turret

### Electronics

| Qty | Part | Specification | Indicative price |
|---|---|---|---|
| 1 | Seeed XIAO ESP32-C6 | Already available | $5–10 |
| 1 | Benewake TF-Luna | Lidar, used over I2C | $25 |
| 1 | Laser module | 650 nm dot, ≤1 mW Class 2, 5 V, built-in driver, adjustable focus, metal 10–12 mm body; for example Picotronic | €10–20 |
| 1 | Servo | MG996R (bought); see [the servo decision](decisions.md#12-servo) | – |
| 1 | Logic-level N-MOSFET | AO3400 or similar, switches the laser | – |
| 1 | RGB LED | Common cathode | – |
| 1 | Push button | Calibrate | – |
| 1 | Schottky diode | 1N5819 | – |

### Resistors and capacitors

| Qty | Value | Purpose |
|---|---|---|
| 1 | 100 Ω | MOSFET gate |
| 1 | 10 kΩ | MOSFET gate pull-down |
| 1 | 150 Ω | Red LED |
| 2 | 47–68 Ω | Green and blue LED |
| 1 | 100 kΩ | Battery divider, top |
| 1 | 33 kΩ | Battery divider, bottom |
| 1 | 1000 µF | Across the servo supply |
| 1 | 10 µF | Next to the TF-Luna |
| 1 | 10 kΩ | Only for the potentiometer tap |
| 1 | 1 kΩ | Only for an STS3215 |

### Power

| Qty | Part | Specification |
|---|---|---|
| 2 | 18650 cells | Brand-name, unprotected: Samsung 25R, Molicel P28A or LG MJ1. Buy from a reputable battery shop |
| 1 | BMS | 2S (7.4 V), with balancing, 8–10 A; for example HX-2S-D20 |
| 1 | Charger | USB-C 2S boost charger based on the IP2326 |
| 1 | Buck converter | Mini560, fixed 5 V, 5 A (about €2), or Pololu D36V50F5 |
| 1 | Rocker switch | On/off |

Avoid MP1584 and LM2596 converters: they realistically handle only 1.5–2 A.

### Mechanical

| Qty | Part | Purpose |
|---|---|---|
| 1 | ¼"-20 nut | Tripod mount |
| 3 | M3 heat-set insert | Lid |
| 3 | M3 × 8 screw | Lid |
| 1 | 10 mm velcro strap | Batteries |
| 1 | Thin-section or small lazy-susan bearing | Carries the dome |
| 2 | M2.5 self-tapping screw | Servo retainers, only for the STS3215 base |
| – | M3 or M4 screws | Servo ears, only for an MG996R base |
| – | PETG filament | Housing; clear or tinted for the dome |

Optional: a small buzzer on spare pin D10.

## Hub

| Qty | Part | Specification |
|---|---|---|
| 1 | Raspberry Pi Zero 2 W | With a pin header |
| 1 | microSD card | 32 GB, A1 or A2, Samsung or SanDisk |
| 1 | USB power bank and micro-USB cable | 10,000 mAh or more |
| 1 | MAX98357A | I2S amplifier |
| 1 | Speaker | 3 W, 4 Ω |
| 1 | Illuminated arcade button | Arm and disarm |
| 1 | Key switch | Master control |
| 1 | Push button | Panic or test |
| 1 | OLED display | SSD1306, 0.96" or 1.3", I2C |
| 1 | Transistor | Button LED |

Optional:

- Piezo siren rated from 3 V ("DC 3–24 V"), with an AO3400 or IRLZ44N MOSFET and 10 kΩ pull-down
- 5 V WS2812 LED ring behind a red dome
- GL.iNet Mango or Opal travel router for large venues (€25–40)

## Kit accessories

- One tripod per turret
- Aerosol haze spray
- USB-C chargers
- Foam-lined carrying case
