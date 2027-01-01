# Decisions

See the [status labels](README.md#status-labels) for the meaning of each status.

| # | Subject | Choice | Status |
|---|---|---|---|
| 1 | Detection | Lidar distance tripwire, visible laser for show | Decided |
| 2 | Lidar | Benewake TF-Luna | Proposed |
| 3 | Turret controller | Seeed XIAO ESP32-C6 | Decided |
| 4 | Communication | Wi-Fi with MQTT | Proposed |
| 5 | Turret language | C++ | Decided |
| 6 | Startup behaviour | Register, three sweeps, then laser on | Decided |
| 7 | Turret power | 2S 18650 pack with 5 V buck converter | Proposed |
| 8 | Laser | 650 nm red dot, ≤1 mW, Class 2 | Proposed |
| 9 | Hub computer | Raspberry Pi Zero 2 W | Decided |
| 10 | Alarm | 5 V speaker, optional piezo siren | Proposed |
| 11 | Turret base | Printed cylinder with tripod mount | Decided |
| 12 | Servo | MG996R bought; feedback method undecided | Open |
| 13 | Hub software | Go with an Angular web interface | Decided |
| 14 | MQTT broker | Built into the hub program | Proposed |
| 15 | Turret Wi-Fi setup | Over Bluetooth, with a code per turret | Decided |

## 1. Lidar instead of beam-break detection

**Why:** the kit must be portable. The lidar learns any room during its startup sweep.

**Rejected:**
- *Fixed laser and receiver:* does not work with a sweeping beam.
- *Retroreflective tape with a photodiode:* a true beam break and cheaper, but needs tape on every wall. It remains the better fit for a permanent room.
- *Portable reflector posts:* 100° sweeps would need several wide panels per turret.

**Consequence:** the sensed zone is slightly wider than the visible beam.

## 2. TF-Luna

**Why:** narrow beam, 8 m range, up to 250 readings per second, about $25.

**Alternatives:** TFmini-S for 12 m range (about $40). The VL53L0X and VL53L1X were rejected because their beams, around 25°, are far too wide.

## 3. XIAO ESP32-C6

**Why:** small and inexpensive, with both Wi-Fi and Zigbee, so the radio choice stays open. The owner already has this board.

## 4. Wi-Fi with MQTT instead of Zigbee

**Why:** custom messages are simple to define, phones use the same network, and traffic is easy to inspect from a laptop. Zigbee needs custom clusters and converters.

**Trade-off:** Wi-Fi uses more power, but the servo and lidar use far more than the radio.

**Reconsider if** battery life becomes a problem, a mesh is needed, or turrets should appear in Home Assistant. That requires a Sonoff ZBDongle-E on the hub and new turret communication code, but no new turret hardware.

## 5. C++ on the turrets

Rust on the ESP32-C6 was explored and is possible, but it was only a question. The turrets use C++ on the Arduino-ESP32 core, with FreeRTOS tasks. The hub is written in Go; see [decision 13](#13-go-and-angular-on-the-hub).

## 6. Startup sequence

**Why:** LED colours make the state visible without a phone, and three sweeps reveal an unreliable baseline. The laser stays off until the turret is ready. Details are in [turret firmware](turret/firmware.md).

## 7. Two cells in series

**Why:** 7.4 V nominal lets an efficient buck converter produce 5 V. Cells in parallel would need a boost converter, which is less efficient and more likely to sag during servo peaks.

**Option:** 2S2P (four cells) doubles the runtime with the same BMS and converter.

## 8. Class 2 red laser

**Why:** players walk through the beams at eye height. Many cheap "5 mW" modules are Class 3R, and some exceed their label.

**Option:** a 520 nm direct-diode green module at ≤1 mW looks about 5–6 times brighter. Avoid 532 nm DPSS modules, which can leak invisible infrared.

## 9. Raspberry Pi Zero 2 W

**Why:** small, inexpensive and low power. This replaces the earlier proposal of a Pi 4.

**Trade-off:** 512 MB of memory and weaker Wi-Fi range. A travel router can extend the range.

## 10. 5 V alarm

**Why:** staying at 5 V removes the boost converter needed for a 12 V siren. A speaker can play both siren sounds and voice lines. A wide-voltage piezo siren can add volume, and a WS2812 ring behind a red dome replaces a 12 V beacon.

## 12. Servo

The design started with the Feetech STS3215, which reports its real position. The servo actually bought is an **MG996R**, which does not.

| Option | Feedback | Cost | Notes |
|---|---|---|---|
| MG996R as is | No | Already bought | Needs a separate baseline per sweep direction |
| MG996R with potentiometer tap | Yes, analog | Almost free | Recommended first step; requires opening and soldering the servo |
| Feetech STS3032 or SCS0009 | Yes | €8–12 | Micro size, weaker and less durable |
| Hiwonder LX-16A | Yes | €12–15 | Full-size bus servo |
| Feetech STS3215 | Yes | About $15 | Best value if buying new; fits the current base model |

## 13. Go and Angular on the hub

**Why:** Go produces one small program with low memory use, which suits the Zero 2 W. The Angular application is built in advance and included in that program, so the Pi does not need Node.js.

**Alternatives:** C#/.NET and Node.js for the hub, and plain HTML and JavaScript for the interface.

## 14. Built-in MQTT broker

**Why:** nothing else to install or configure on the Pi, and the whole system can be tested on a development computer. It uses the mochi-mqtt library and replaces the earlier idea of a separate Mosquitto service.

## 15. Turret Wi-Fi setup over Bluetooth

**Why:** turrets must also work on an existing Wi-Fi network. The ESP32-C6, Pi 4 and Zero 2 W all have Bluetooth, so no extra hardware is needed. A random code on each turret keeps the Wi-Fi password from being sent to a fake device.

**Consequences:** the hub does not store the codes. On a shared network, the website needs a PIN and MQTT needs passwords. The hub's own hotspot remains the default.

Details and the plan are in [turret Wi-Fi setup](wifi-setup.md).
