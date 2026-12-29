# G15Ctrl

A lightweight, MIT-licensed replacement for the thermal functions of Alienware Command Center (AWCC) on **Dell G15 5530** (Windows and Linux).

- **Verified hardware:** Dell G15 5530, BIOS `1.37.0` on Windows (profiles, G-Mode, Fn+F9 hotkey, watchdog recovery, tray, dashboard, and curve editor).
- **Linux status:** Requires a kernel with `alienware-wmi` G15 5530 support (6.18 or a distribution backport). If absent, G15Ctrl stays read-only.
- **No RGB control:** No `VID_187C` lighting controller is present on this model.

## Safety Design

1. Uses only Dell firmware interfaces (`root\wmi:AWCCWmiMethodFunction` on Windows, `alienware-wmi` sysfs on Linux). No EC, port, MSR, PCI, voltage access, or custom kernel drivers.
2. Firmware stays in charge of cooling. Fan boost only adds speed on top of firmware control.
3. Compile-time allowlists restrict callable WMI methods/opcodes and writable sysfs paths.
4. State is snapshotted before multi-step writes and rolled back on failure.
5. Startup, quit, termination, sleep, and crash recovery restore boost `0` and **Balanced** (`0xA0`).
   - Windows uses a detached watchdog process watching the main process.
   - Linux uses systemd `ExecStopPost` and a `system-sleep` hook.
6. If AWCC itself is running (not Dell TechHub alone), G15Ctrl performs one safe reset if dirty and locks into read-only mode. Never stops or uninstalls Dell software.
7. Minimum 3 s cooldown between G-Mode changes (failsafe and safe reset bypass this limit).
8. Thermal failsafe engages G-Mode if CPU >= 95 °C or GPU >= 87 °C for 3 s, releasing once both drop 8 °C below.
9. Zero outbound network traffic, telemetry, or auto-update.

## Usage

### Windows (Portable)

Extract `g15ctrl-<version>-windows-amd64.zip` to any folder and run as Administrator (UAC prompt is embedded in the manifest):

```powershell
# Launch tray applet (includes global Fn+F9 hotkey, watchdog, power monitor, and dashboard)
.\g15ctrl.exe tray

# CLI commands
.\g15ctrl.exe status
.\g15ctrl.exe mode balanced    # or: battery, quiet, performance, custom, gmode, 0xA0..0xA5
.\g15ctrl.exe gmode on         # or: off, toggle
.\g15ctrl.exe reset            # restore boost 0 and Balanced
.\g15ctrl.exe probe            # read-only discovery report
.\g15ctrl.exe probe --keys     # capture Fn+F9 virtual key code
.\g15ctrl.exe diagnostics      # sanitized report for troubleshooting
```

**Start at logon (opt-in, off by default):** allowed only when `g15ctrl.exe` sits inside `Program Files` or `Program Files (x86)`:

```powershell
.\g15ctrl.exe autostart on     # or: off, status
```

Config is stored beside the executable in `g15ctrl.json`.

### Linux

Extract `g15ctrl-<version>-linux-amd64.tar.gz` and install the root systemd service:

```sh
tar -xzf g15ctrl-<version>-linux-amd64.tar.gz
cd g15ctrl-<version>-linux-amd64
sudo ./install-linux.sh
```

Run the unprivileged tray client (connects over `/run/g15ctrl/g15ctrl.sock`, checked with `SO_PEERCRED`):

```sh
g15ctrl tray
```

Uninstall cleanly (add `--purge` to remove `/etc/g15ctrl`):

```sh
sudo ./uninstall-linux.sh
```

## Known Limits

- Keyboard RGB / AlienFX is out of scope.
- G-Mode may mainly change fan behaviour rather than guarantee higher performance.
- On Linux G-Series, `performance` is G-Mode (one control, not two).
- On Windows, close AWCC before making changes.

## Recovery

1. Run `g15ctrl reset` (as Administrator / root).
2. If G15Ctrl was force-killed on Windows, the watchdog restores safe state within ~3–5 s automatically.
3. On Linux, stopping `g15ctrl.service` triggers `ExecStopPost=/usr/local/bin/g15ctrl reset`.
4. If firmware ever remains unresponsive, shut down and perform a cold reboot.

## Building from Source

Requires Go (`CGO_ENABLED=0`, no C compiler or Visual Studio):

```powershell
# Windows
.\scripts\build.ps1
.\scripts\package-windows.ps1 -Version 1.0.0
```

```sh
# Linux / macOS
./scripts/build.sh
./scripts/package-linux.sh 1.0.0
```

## License

MIT License — see [LICENSE](LICENSE).

## Non-Affiliation Notice

G15Ctrl is an independent open-source project and is not affiliated with, sponsored by, or endorsed by Dell Technologies Inc. or Alienware. All trademarks belong to their respective owners.
