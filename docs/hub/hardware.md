# Hub hardware

The hub is a **Raspberry Pi Zero 2 W** in a 3D-printed box, powered by a USB power bank. See the [component list](../components.md#hub).

The software is a 32-bit ARMv6 build, so it should also start on an original Pi Zero W, but that is untested.

## Points to check for the Zero 2 W

- It supports 2.4 GHz Wi-Fi only, which suits the turrets.
- Its Wi-Fi range is weaker than that of a Pi 4. Test the range and the number of turrets and phones in practice. A travel router is the fallback.
- It has no clock battery. Without internet its clock can be wrong; the web interface corrects for this using the phone's clock.
- It is powered through micro-USB. Some power banks switch off at a low load, so test yours.
- The pin header may need soldering.

## GPIO

Only the siren is supported by the software so far. The other pins are proposed.

| Function | Pin (BCM) |
|---|---|
| Siren MOSFET | GPIO17 (start the hub with `-siren-pin 17`) |
| OLED I2C | GPIO2 (SDA), GPIO3 (SCL) |
| Arm button | GPIO27 |
| Key switch | GPIO22 |
| Arm button LED, through a transistor | GPIO23 |
| I2S amplifier | GPIO18, GPIO19, GPIO21 |
| Panic or test button | Open |
| WS2812 light ring | Open; GPIO18 and GPIO21 are taken by audio |

## Alarm

- **Main alarm (proposed):** MAX98357A with a 3 W, 4 Ω speaker on 5 V, for siren sounds and voice lines such as "Intruder detected in sector 3".
- **Siren (optional):** a wide-voltage piezo siren on 5 V, roughly 90–95 dB.
- **Light (optional):** a 5 V WS2812 ring behind a red dome, animated as a rotating beacon.

## Wiring notes

- Buttons connect to GND and use the Pi's internal pull-ups.
- A GPIO pin cannot drive a siren directly, so use a MOSFET.
- Add a 10 kΩ pull-down to the siren MOSFET gate, so it stays silent during boot.
- No Zigbee hardware is needed.
