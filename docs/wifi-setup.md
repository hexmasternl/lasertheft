# Turret Wi-Fi setup

How a turret gets the Wi-Fi details it needs to reach the hub. **Nothing in this document has been built yet.**

## Two ways to play

| Situation | Network |
|---|---|
| Playing elsewhere (default) | The hub's own hotspot. Set up each turret once; the network stays the same everywhere |
| Playing at home | An existing Wi-Fi network that the hub is also connected to |

Both use the same setup. Bluetooth Low Energy (BLE) only hands over the Wi-Fi details. The game itself always uses Wi-Fi and MQTT.

An alternative for home use needs no existing Wi-Fi: connect the hub to the network by cable, and keep its Wi-Fi as the turret hotspot. A Zero 2 W needs a USB network adapter for this.

## Setup flow

```mermaid
sequenceDiagram
    actor User
    participant Hub
    participant Turret
    Turret->>Hub: Visible over Bluetooth as Turret-4F2A
    Hub->>User: New turret found
    User->>Hub: Setup code from the label
    Hub->>Turret: Encrypted: Wi-Fi details and MQTT password
    Turret->>Turret: Join Wi-Fi, switch Bluetooth off
    Turret->>Hub: Find the hub and register over MQTT
```

- A turret enters setup mode only when it has no Wi-Fi details, or when the calibrate button is held during startup.
- Once set up, it reconnects by itself after every start.
- If the known network is temporarily unavailable, the turret keeps trying. It does not enter setup mode by itself.

## Setup code

Each turret has its own random code on a label under the base, out of sight of the players:

```text
LASERTHEFT TURRET
Name:  Turret-4F2A
Code:  K7MP-4XQR-9TWH
```

| Item | Secret | Origin |
|---|---|---|
| Name | No | Derived from the hardware address |
| Code | Yes | Random: 12 characters, without lookalikes such as `0`/`O` and `1`/`I` |

The code proves that both sides are genuine and protects the encryption. It is never sent over the air. It must not be derived from the hardware address or turret number, because others can see or guess those.

A script creates the code when the firmware is first loaded over USB. It stores the code separately from the firmware, so normal updates keep it, and produces the label text. If the label is lost, create a new code over USB. A QR code on the label is a later convenience.

## What is stored where

| Data | Stored on | Used |
|---|---|---|
| Setup code | Turret and its label | Only during Wi-Fi setup |
| Wi-Fi name and password | Turret | Every time it connects |
| MQTT password, unique per turret | Turret and hub | Every time it connects |
| Turret ID, name and settings | Hub | Every game |

**The hub does not keep a list of setup codes.** It forgets a code after use. Remembering codes would save some typing on a new network, but would expose them all to anyone with the hub's SD card.

The setup code does not control who may join the game. The MQTT password does: the hub creates one per turret, sends it during setup, and accepts only turrets it has set up.

## Security

- **Use Espressif's Wi-Fi provisioning**, which supports BLE, encryption and a setup code. Do not design our own encryption.
- **Do not rely on standard Bluetooth pairing.** Without a screen or keyboard on the turret, pairing cannot prove which device is on the other side.
- **Use a guest network if possible.** Someone who steals a turret may be able to read the Wi-Fi password from its memory.
- **Protect the hub on a shared network.** The website and MQTT have no login today, so anyone on the same Wi-Fi can control the game. Add a PIN for the website and MQTT passwords first.

## Requirements for an existing network

- 2.4 GHz Wi-Fi; the turrets do not support 5 GHz.
- No login page, as in many hotels.
- Devices must be able to reach each other. Some guest networks block this.

The hub's address can change on such a network, so the hub announces itself through mDNS and the turrets look it up.

## Plan

1. **Turrets and hub basics**
   - Turret firmware with BLE setup, using Espressif's phone app to send the Wi-Fi details
   - Script that creates the setup code
   - Hub announcement through mDNS
   - PIN for the website and a password for MQTT. The phone app sends only Wi-Fi details, so this password is loaded into the turrets over USB for now
2. **Setup from the hub**
   - Find and set up turrets from the hub's website
   - Unique MQTT password per turret, sent during setup

## To work out

- Which security version of Espressif's provisioning the Arduino core supports. Prefer version 2, which resists guessing the code best.
- How the hub gets the Wi-Fi password: read it from the Pi's network settings, or ask the user.
- How to talk to the turrets over Bluetooth from Go, and which permissions the hub service needs.
- How Bluetooth setup mode is shown on the LED.
