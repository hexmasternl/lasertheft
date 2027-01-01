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

Use **Raspberry Pi OS Lite (64-bit)**. Build and copy the program from your computer, replacing `user@raspberrypi`:

```powershell
./build.ps1
scp bin/lasertheft-hub deploy/lasertheft-hub.service user@raspberrypi:
```

Then, on the Pi:

```bash
sudo install -m 755 lasertheft-hub /usr/local/bin/
sudo install -m 644 lasertheft-hub.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable lasertheft-hub
sudo systemctl restart lasertheft-hub
```

Open `http://raspberrypi.local`, or the Pi's IP address. View the log with `journalctl -u lasertheft-hub -f`.

Repeat the same steps to update.

### Make the Pi a Wi-Fi hotspot

> This disconnects the Pi from your own Wi-Fi, including an SSH session over Wi-Fi. Install the hub first.

```bash
sudo nmcli connection add type wifi ifname wlan0 con-name lasertheft ssid lasertheft \
  802-11-wireless.mode ap 802-11-wireless.band bg ipv4.method shared \
  wifi-sec.key-mgmt wpa-psk wifi-sec.psk 'CHOOSE-A-PASSWORD' \
  connection.autoconnect yes connection.autoconnect-priority 10
sudo nmcli connection up lasertheft
```

Connect a phone to `lasertheft` and open `http://10.42.0.1`. Turrets use the same address on port 1883.

To return to your own Wi-Fi: `sudo nmcli connection down lasertheft`.

## Security

There is no login. Anyone on the same network can control the game, so the Wi-Fi password is the protection. Do not expose the hub to the internet.
