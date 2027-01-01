# Turret firmware

No firmware has been written yet. This is the intended design.

**Platform:** C++ on the Arduino-ESP32 core 3.x. Libraries discussed: PubSubClient for MQTT, and ESP32Servo for the MG996R. Wi-Fi details arrive through [Bluetooth setup](../wifi-setup.md).

## Startup

```mermaid
stateDiagram-v2
    [*] --> Connecting
    Connecting --> Registering: Wi-Fi connected
    Registering --> Calibrating: ID received
    Calibrating --> Failed: sweeps differ too much
    Failed --> Calibrating: button or hub command
    Calibrating --> Ready: baseline saved, hub informed
    Ready --> Tripped: beam interrupted
    Tripped --> Ready: reset (rules open)
    Ready --> Calibrating: button or hub command
```

| State | LED | Laser |
|---|---|---|
| Connecting, registering | Slow red blink | Off |
| Calibrating | Solid blue | Off |
| Calibration failed | Fast red flash | Off |
| Ready and armed | Solid green (proposed) | On |
| Tripped | Solid red (proposed) | Open |

1. The turret connects to the Wi-Fi network and announces its MAC address.
2. The hub replies with an ID, such as `T3`. The turret stores it in flash and keeps it after a restart.
3. The turret makes three back-and-forth sweeps, recording the distance every 1–2°.
4. If readings at any angle differ too much (for example 5 cm or 3%), calibration fails. Someone may have walked past, or a surface may be too shiny. The turret reports this and waits for the button or a hub command.
5. Otherwise it saves the average as its baseline and reports ready. **Only then does the laser turn on.**

## Detection

- Compare each reading with the baseline at the same angle.
- Trip only after 2–3 consecutive short readings, to filter out glitches.
- Skip angles marked as ignored, such as those facing another turret.
- Use a slightly different lidar sample rate on each turret.

### MG996R without feedback

The firmware knows only the commanded angle. The servo has slack and lags, so the same commanded angle can point to different spots per direction. Therefore:

- Keep a **separate baseline for each sweep direction**.
- Move in small steps.
- Consider switching off the servo signal during pauses, to reduce buzzing.

With the potentiometer tap, average a few analog samples and use the measured angle.

## Tasks

The ESP32-C6 has one main core, so FreeRTOS tasks take turns. Detection gets the highest priority.

| Task | Priority | Work |
|---|---|---|
| Sensor | High | Move servo, read lidar, compare, detect trips |
| Comms | Medium | Own the MQTT connection; the only task that talks to the hub |
| Telemetry | Low | Read the battery about every 30 seconds |

Tasks pass messages to the comms task through a queue, because most MQTT libraries are not safe to call from several tasks.

```cpp
enum class MsgType : uint8_t { Trip, Battery, Status };

struct Msg {
  MsgType type;
  uint16_t value;   // angle, millivolts or status code
};

QueueHandle_t outbox;   // xQueueCreate(10, sizeof(Msg))

void reportTrip(uint16_t angle) {
  Msg msg{MsgType::Trip, angle};
  xQueueSendToFront(outbox, &msg, 0);   // alarms go before battery reports
}
```

Use `vTaskDelay()` in task loops, so that other tasks and the Wi-Fi stack get time to run.

## Settings from the hub

Sweep speed, pause interval, start angle, and enabled or disabled. See [messages](../architecture.md#messages).
