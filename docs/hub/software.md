# Hub software

The hub software is in [`/hub`](../../hub/README.md), which also explains how to develop and install it. It is written in Go with an Angular web interface.

The MQTT broker, game logic and web interface are one program. Live updates reach the browser through server-sent events.

## What works

- **Registration:** each new turret gets a unique ID, and is recognised by its MAC address when it returns.
- **Settings:** name, sweep speed, pause, start angle and enabled state per turret. They are saved on the Pi and sent to the turret.
- **Monitoring:** status and battery voltage. A turret is offline after 15 seconds of silence.
- **Arm and disarm:** arming needs at least one enabled turret that is online and ready.
- **Alarm:** shown in the web interface, played on any phone or computer with sound switched on, and optionally a siren on a GPIO pin.
- **Calibration:** on request, per turret.
- **Activity log:** the last 50 events, kept until the hub restarts.

## Game rules

- A trip counts only while the system is armed and the turret is enabled.
- The alarm continues until someone resets it or disarms the system.
- Resetting the alarm leaves the system armed. Disarming also silences the alarm.
- The hub always starts disarmed.

## Not built yet

- Speaker output through the I2S amplifier
- Physical buttons, key switch and OLED
- [Turret setup over Bluetooth](../wifi-setup.md), mDNS, website PIN and MQTT passwords
- Synchronised sweeps
- Timers, scores or other game modes

The messages are described in the [architecture](../architecture.md#messages).
