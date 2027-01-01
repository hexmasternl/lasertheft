# Lasertheft hub

The hub runs on a Raspberry Pi Zero 2 W. It is one program that contains:

- the MQTT broker that the turrets connect to
- the game logic
- the web interface

No separate MQTT broker, web server or internet connection is needed.

## Develop

Requires Go and Node.js. Run each command in its own terminal, from this folder:

```powershell
go run .                                  # the hub: MQTT on 1883, API on 8080
go run ./cmd/turretsim -trip-every 20s    # three simulated turrets
npm --prefix web ci; npm --prefix web start   # web interface on http://localhost:4200
```

The simulator replaces real turrets. With `-trip-every`, they trip at that interval while the system is armed.

Run the tests with `go test ./...`.

| Folder | Contents |
|---|---|
| `internal/game` | State and rules |
| `internal/broker` | MQTT broker and messages |
| `internal/server` | Web server and API |
| `internal/siren` | Optional siren on a GPIO pin |
| `web` | Angular application |
| `cmd/turretsim` | Turret simulator |

## Options

| Option | Default | Meaning |
|---|---|---|
| `-http` | `:8080` | Address of the web interface |
| `-mqtt` | `:1883` | Address of the MQTT broker |
| `-data` | `data/turrets.json` | File with the known turrets and their settings |
| `-siren-pin` | `-1` | GPIO pin (BCM) of the siren MOSFET; `-1` means no siren |

## Install on the Raspberry Pi

See [install.md](install.md).

## Security

There is no login. Anyone on the same network can control the game, so the Wi-Fi password is the protection. Do not expose the hub to the internet.
