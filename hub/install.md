# Install the hub on the Raspberry Pi

You build the hub on your computer and copy it to the Pi over SSH. The Pi needs no Go, Node.js, screen or keyboard.

> Do not use `go run` or `go build` on the Pi. Compiling there is slow, and the 512 MB of a Zero 2 W may not be enough.

## You need

- A Raspberry Pi Zero 2 W or Raspberry Pi 4 with Raspberry Pi OS Lite, 32-bit or 64-bit
- SSH access to the Pi
- A computer with Go, Node.js and PowerShell 7

In the commands below, replace `user` with your user name on the Pi, and `pi-address` with its name or IP address.

## 1. Build

On your computer, in the `hub` folder:

```powershell
./build.ps1
```

This creates `bin/lasertheft-hub`, with the website included.

## 2. Copy

```powershell
scp bin/lasertheft-hub deploy/lasertheft-hub.service user@pi-address:
```

Do not forget the `:` at the end. Without it, `scp` makes a local file called `user@pi-address` instead of copying to the Pi.

## 3. Test

In an SSH session on the Pi:

```bash
cd ~
chmod +x lasertheft-hub
./lasertheft-hub
```

The log shows `hub started`. Open `http://pi-address:8080` in a browser. Press `Ctrl+C` in the SSH session to stop the hub.

## 4. Install as a service

The service starts the hub at every boot, and keeps it running after you close SSH:

```bash
cd ~
sudo install -m 755 lasertheft-hub /usr/local/bin/
sudo install -m 644 lasertheft-hub.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable lasertheft-hub
sudo systemctl restart lasertheft-hub
systemctl status lasertheft-hub
```

The status should be `active (running)`. Press `q` to leave that screen.

The website is now at `http://pi-address`, without `:8080`. Turrets are saved in `/var/lib/lasertheft/turrets.json`.

## Update

Repeat steps 1, 2 and 4. Known turrets and their settings are kept.

## Optional: siren

For a siren on GPIO17, run `sudo systemctl edit lasertheft-hub` and add:

```ini
[Service]
ExecStart=
ExecStart=/usr/local/bin/lasertheft-hub -http :80 -data /var/lib/lasertheft/turrets.json -siren-pin 17
```

Then run `sudo systemctl restart lasertheft-hub`. This has not been tested with a real siren yet.

## Optional: make the Pi a Wi-Fi hotspot

This lets the kit work anywhere, without other Wi-Fi. It has not been tested on the Pi yet.

> **This disconnects the Pi from your own Wi-Fi, and ends an SSH session over Wi-Fi.** Finish the installation first. Afterwards, connect your computer to the hotspot to use SSH again.

```bash
sudo nmcli connection add type wifi ifname wlan0 con-name lasertheft ssid lasertheft \
  802-11-wireless.mode ap 802-11-wireless.band bg ipv4.method shared \
  wifi-sec.key-mgmt wpa-psk wifi-sec.psk 'CHOOSE-A-PASSWORD' \
  connection.autoconnect yes connection.autoconnect-priority 10
sudo nmcli connection up lasertheft
```

Connect to the `lasertheft` network and open `http://10.42.0.1`. SSH and the turrets use the same address.

To go back to your own Wi-Fi until the next boot, run `sudo nmcli connection down lasertheft`. To remove the hotspot permanently, run `sudo nmcli connection delete lasertheft`.

## Troubleshooting

| Problem | Solution |
|---|---|
| `go run` seems to hang after downloading | It is compiling, which is too heavy for the Pi. Press `Ctrl+C` and build on your computer |
| `Exec format error` | The program was built for another processor. Build with `build.ps1` and copy it again. If it stays, compare `uname -m` with `file ~/lasertheft-hub` |
| `address already in use` during the test | The service is already running. Stop it with `sudo systemctl stop lasertheft-hub` |
| The page says the web interface was not built | Build with `build.ps1`, which includes the website |
| The service does not start | Run `journalctl -u lasertheft-hub -n 30 --no-pager` |
