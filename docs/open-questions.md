# Open questions

## To decide

- [ ] **Servo:** keep the MG996R as is, add the potentiometer tap, or buy an STS3215? This affects wiring, firmware and the base model.
- [ ] **Number of turrets** in the first kit.
- [ ] **Wi-Fi setup:** the [details still to work out](wifi-setup.md#to-work-out).
- [ ] **Game rules:** confirm the [current rules](hub/software.md#game-rules), and decide on timers or scores.

## To design

- [ ] Base model for the MG996R, if it stays.
- [ ] Dome, including its bearing and attachment to the servo.
- [ ] Adjustable holder that aligns the laser with the lidar.
- [ ] Hub enclosure.
- [ ] Hub GPIO pins for the panic button and WS2812 ring.

## To measure or verify

- [ ] Actual sizes of the servo, BMS, charger, Mini560, rocker switch and push button.
- [ ] Potentiometer voltage stays below 3.3 V over the whole sweep, if that option is chosen.
- [ ] Repeatability of the sweep, and a suitable calibration tolerance.
- [ ] Battery runtime.
- [ ] Hub on a real Pi Zero 2 W: Wi-Fi range, number of devices and the siren output. It has only run on a Pi 4 so far.
- [ ] Laser output class of the purchased module.

## Points found while documenting

These were not settled in the conversation and need attention:

- **Runtime estimate.** The conversation gave 3–3.5 hours at 0.5 A from the 5 V rail. By calculation, 2.5 Ah × 7.4 V = 18.5 Wh, and a 2.5 W load at 90% converter efficiency gives over 6 hours. Real servo load may be higher, so measure it.
- **Queue example.** The example code sent the text `"TRIP"` through a queue with 64-byte items. FreeRTOS always copies the full item size, so that reads past the end of the text. The [firmware design](turret/firmware.md#tasks) uses a message struct instead.
- **Servo pin at boot.** D6 is also the ESP32-C6's default serial output, which can carry boot messages. Check whether the MG996R twitches at power-on. If so, move its signal to another pin.
- **Battery sense position.** Connect the divider after the power switch, so it does not drain the pack or feed the unpowered ESP32.
