# Architecture

```mermaid
flowchart LR
    T1[Turret T1] <-->|Wi-Fi / MQTT| B
    T2[Turret T2] <-->|Wi-Fi / MQTT| B
    T3[Turret Tn] <-->|Wi-Fi / MQTT| B
    subgraph Hub [Hub: Raspberry Pi Zero 2 W]
        B[MQTT broker] <--> P[Game logic]
        P --> A[Speaker, siren, light]
        C[Buttons, key switch] --> P
        P --> O[OLED]
        P <--> D[Web interface]
    end
    D <-->|Wi-Fi| Phone
```

| Part | Responsibility |
|---|---|
| Turret | Sweep, measure, calibrate, detect trips, report status |
| Hub | Provide the network, assign IDs, store turret profiles, arm and disarm, sound the alarm |
| Phone | Arm, disarm and change difficulty in a browser |

## Detection principle

The visible laser does not detect anything. A narrow-beam lidar next to it works as a **distance tripwire**:

1. At startup the turret records the background distance at each angle.
2. During play it compares each reading with the stored distance for that angle.
3. Several noticeably shorter readings in a row mean something is in the beam.

The lidar cone is wider than the visible beam, so a player can trip it while just missing the visible line:

| Distance | Spot width at 1.5° |
|---|---|
| 1 m | about 2.6 cm |
| 3 m | about 8 cm |
| 5 m | about 13 cm |
| 8 m | about 21 cm |

## Several turrets in one room

Lidars can occasionally disturb each other when one points into another, or when two beams hit the same spot at the same moment. Mitigations:

- Require 2–3 consecutive short readings.
- Ignore angles at which a turret looks directly at another turret.
- Mount turrets at heights 10–20 cm apart.
- Give each turret a slightly different sample rate.
- Optionally, fit an IR-blocking hood around the sensor window.

## Network

The Pi is its own Wi-Fi hotspot, so the kit does not depend on a venue. For large spaces, a GL.iNet travel router can provide the network instead.

The hub and turrets should also work on an existing Wi-Fi network. Turrets will receive the Wi-Fi details over Bluetooth; see [turret Wi-Fi setup](wifi-setup.md).

## Messages

The hub implements these messages, and the turret firmware must follow them. All payloads are JSON. The broker listens on port 1883.

| Direction | Topic | Payload |
|---|---|---|
| Turret → hub | `lasertheft/register` | `{"mac":"AA:BB:CC:DD:EE:01"}` |
| Hub → turret | `lasertheft/register/{mac}` | `{"id":"T1"}` |
| Turret → hub | `lasertheft/turret/{id}/status` | `{"state":"ready"}` |
| Turret → hub | `lasertheft/turret/{id}/trip` | `{"angle":42}` |
| Turret → hub | `lasertheft/turret/{id}/battery` | `{"millivolts":7600}` |
| Hub → turret | `lasertheft/turret/{id}/config` (retained) | `{"enabled":true,"sweepSpeed":50,"pauseMs":500,"startAngle":40}` |
| Hub → turret | `lasertheft/turret/{id}/command` | `{"command":"calibrate"}` |
| Hub → all | `lasertheft/all/state` (retained) | `{"armed":true,"alarm":false}` |

Rules for the turret:

1. In the reply topic, `{mac}` is lower case without separators, such as `aabbccddee01`. Subscribe to it **before** registering.
2. Register after every start and every reconnect.
3. The status is `calibrating`, `calibration_failed` or `ready`. Send it on every change and every 5 seconds as a heartbeat.
4. Angles are whole degrees on the servo's 0–180° scale. Speed is in degrees per second.
5. When `enabled` is false, stop sweeping and switch the laser off.
6. After a trip, show the tripped state until `alarm` is false again.
