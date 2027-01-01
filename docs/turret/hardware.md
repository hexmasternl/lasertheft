# Turret hardware

See the [component list](../components.md#per-turret) for the parts.

## Overview

```mermaid
flowchart LR
    USB[USB-C charger<br/>IP2326, 2S] --> BMS[2S BMS<br/>2× 18650]
    BMS --> SW[Rocker switch]
    SW --> BUCK[Mini560<br/>5 V, 5 A]
    BUCK -->|5 V| LIDAR[TF-Luna]
    BUCK -->|5 V| SERVO[MG996R]
    BUCK -->|5 V| LASER[Laser]
    BUCK -->|5 V via 1N5819| ESP[XIAO ESP32-C6]
    SW -->|100k / 33k divider| ESP
    ESP <-->|I2C| LIDAR
    ESP -->|PWM| SERVO
    ESP -->|MOSFET| LASER
    ESP --> LED[RGB LED]
    BTN[Calibrate button] --> ESP
```

All grounds are connected. The switch sits after the BMS, so the turret can charge while off.

## Pinout

For the MG996R, without position feedback:

| Pin | Function | Connection |
|---|---|---|
| D0 | Battery sense | 100 kΩ / 33 kΩ divider |
| D1 | Calibrate button | To GND, internal pull-up |
| D2 | Laser | MOSFET gate through 100 Ω |
| D3 | LED red | 150 Ω |
| D4 | Lidar SDA | Direct |
| D5 | Lidar SCL | Direct |
| D6 | Servo PWM | Direct |
| D7 | Free | – |
| D8 | LED green | 47–68 Ω |
| D9 | LED blue | 47–68 Ω |
| D10 | Free | For example a buzzer |
| 5V / VBUS | Power in | Mini560 through the 1N5819 |
| GND | Ground | Common |
| 3V3 | Not used | Regulator output |

### Changes per servo option

| Option | Changes |
|---|---|
| MG996R with potentiometer tap | Button moves from D1 to D7. The potentiometer wiper connects to D1 through 10 kΩ. Only D0–D2 can read analog values |
| STS3215 | D6 (TX) connects to the servo data wire through 1 kΩ, and D7 (RX) connects directly. Check that the servo version accepts 3.3 V logic and 5 V power; otherwise use Feetech's adapter board |

## Wiring notes

- **Laser:** positive to 5 V, negative to the MOSFET drain, source to GND. A 10 kΩ gate pull-down keeps the laser off during boot.
- **Lidar:** connect the TF-Luna's config pin to GND to select I2C.
- **LED:** connect the common cathode to GND.
- **Battery sense:** the divider reduces 8.4 V to about 2.1 V.
- **Capacitors:** 1000 µF across the servo supply and 10 µF next to the lidar.
- **Dome cables:** leave slack in a loop. A 100° sweep needs no slip ring.

## Cautions

- **GPIO pins accept 3.3 V only.** Never feed 5 V into one.
- **Never connect the 2S pack to the XIAO battery pads.** They are for a single 3.7 V cell; 8.4 V destroys the board.
- **Fit the 1N5819 with its stripe toward VBUS.** Without it, plugging in USB while the turret is on connects the computer's 5 V to the converter's 5 V.
- **Do not power other parts from 3V3.** It supplies only a small current.
- **Use only a laser that is genuinely ≤1 mW, Class 2.**

For a 2S2P pack, only join cells of the same model and age, charged to the same voltage.
