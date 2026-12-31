# G15Ctrl

A lightweight, MIT-licensed replacement for the thermal functions of Alienware Command Center (AWCC) on the **Dell G15 5530**, built in pure Go (`CGO_ENABLED=0`, no C compiler, zero outbound network traffic).

| Attribute | Value |
| --- | --- |
| **Target Hardware** | Dell G15 5530 (BIOS `1.37.0`) |
| **Platforms** | `windows/amd64` (native WebView2 desktop window) · `linux/amd64` (loopback web dashboard) |
| **Toolchain** | Go `1.27.5` · `CGO_ENABLED=0` (static binary, no MSVC/GCC) |
| **Network / Telemetry** | None — embedded loopback-only server (`127.0.0.1:0`) |
| **License** | [MIT](LICENSE) |

---

## Hardware Support & Verification Matrix

| Component | Windows (Verified on Dell G15 5530, BIOS `1.37.0`) | Linux (Implemented, Pending Probe) |
| --- | --- | --- |
| **Firmware Interface** | `root\wmi:AWCCWmiMethodFunction` (`ACPI\PNP0C14\AWCC_0`) | `alienware-wmi` under `/sys/class/platform-profile/` and `hwmon` |
| **Kernel Requirement** | Built-in WMI via `go-ole` (locked COM thread) | Kernel `6.18` or backport with G15 5530 support (read-only if absent) |
| **Discovered Fans** | `0x32` (CPU Fan → sensor `0x01`), `0x33` (GPU Fan → sensor `0x06`) | Discovered dynamically from `fan*_input` / `fan*_boost` |
| **Discovered Sensors** | `0x01` (CPU), `0x06` (GPU) | Discovered dynamically from `temp*_input` |
| **Thermal Profiles** | `0xA5` Battery · `0xA3` Quiet · `0xA0` Balanced\* · `0xA1` Performance · `0x00` Custom · `0xAB` G-Mode (active firmware profile synced and preserved on start/exit) | `choices` read at runtime (`performance` maps to single G-Mode control) |
| **Charging Modes** | `root\dcim\sysman\biosattributes` (`Adaptive`, `Always AC`, `ExpressCharge`, `Standard`, `Custom` 50–95% / 55–100%) | `/sys/class/power_supply/BAT*/charge_types` & `charge_control_*_threshold` |
| **Fan Boost & Game Shift** | `has_boost=true` · `has_gameshift=true` (G-Mode reports `boost=100`) | `fan*_boost` supported if exposed; Game Shift omitted (single G-Mode control) |
| **G-Mode Hotkey** | `Fn+F9` verified as `F17` (`vk=0x80`), global `MOD_NOREPEAT` | Non-exclusive evdev default `KEY_PERFORMANCE` (`701`) |
| **Crash Recovery** | Detached watchdog verified `< 3 s` after `taskkill /F` | `systemd` `ExecStopPost=/usr/local/bin/g15ctrl reset` |
| **Keyboard RGB** | Out of scope — no `VID_187C` controller present | Out of scope |

\* `0xA0` (Balanced), `0x00` (Custom), and `0xAB` (G-Mode) are confirmed from probe/hardware tests; `0xA5`/`0xA3`/`0xA1` use standard AWCC profile labels.

---

## Safety Architecture & Invariants

1. **Firmware-only interfaces:** Communicates exclusively through AWCC WMI (Windows) and `alienware-wmi` sysfs (Linux). Zero EC, I/O port, MSR, PCI, voltage access, or custom kernel drivers.
2. **Boost-only control:** Dell firmware remains in charge of thermal cooling. Fan boost only adds speed above firmware control and never attempts to stop or slow fans.
3. **Compile-time allowlists:** Windows separates `ReadOnlyInvoker` and `WriteInvoker` with explicit method/opcode maps; forbidden methods (`FWUpdateGPIOtoggle`, `MemoryOCControl`) are excluded at compile time. Linux writes only to discovered `platform-profile/profile` and `hwmon/fan*_boost` paths.
4. **Snapshot, rollback & read-back:** Multi-step changes (such as G-Mode transitions) capture state first via `RunWithRollback` and restore on failure. Every profile, boost, and Game Shift write is verified via read-back.
5. **Safe lifecycle resets:** Startup, clean quit, console-close signals, sleep (`WM_POWERBROADCAST` on Windows; `SIGUSR1` + `system-sleep` hook on Linux), and crashes restore `boost=0` and **Balanced** (`0xA0`).
6. **AWCC conflict guard:** Detects AWCC executables (`AWCC.exe`, `AWCC.Service.exe`, `AWCC.Background.Server.exe`, `AlienwareCommandCenter.exe` — explicitly **not** Dell TechHub alone). Performs one safe reset if dirty, then locks into read-only mode without stopping Dell software.
7. **Rate limiting & cooldown:** Enforces `250 ms` minimum spacing between writes and a `>= 3 s` cooldown between G-Mode toggles. Safe reset and thermal failsafe bypass these limits.
8. **Sensor filtering & stale timeout:** Rejects readings `<= 0 °C` or `> 120 °C`, requires a confirming second sample for jumps `> 15 °C`, and triggers `SafeReset` after `6 s` without a valid reading.
9. **Fan curve smoothing:** Applies `3 °C` peak-hold hysteresis and limits ramp-down speed to `10` boost units per `2 s` poll cycle.
10. **Thermal failsafe:** Engages G-Mode (bypassing cooldown) if CPU `>= 95 °C` or GPU `>= 87 °C` continuously for `3 s`, releasing only once **both** drop `8 °C` below their thresholds.

---

## System Architecture

```text
cmd/g15ctrl/          Single CLI binary (tray, probe, status, mode, gmode, reset, daemon, watchdog, autostart, diagnostics, version)
internal/hal/         Backend interface, mock, locked-thread Windows COM/WMI allowlists, Linux sysfs/hwmon
internal/core/        State machine, validation/clamping, snapshot, rollback, safe reset, limiter, filter, curve, hysteresis, ramp, failsafe, conflict, privilege
internal/daemon/      2 s polling loop, AWCC conflict lock, curve loop, failsafe integration, soak test
internal/safety/      Single-instance lock, Windows watchdog & CleanExitEvent, shutdown/console handlers, power monitors, autostart
internal/hotkey/      Windows RegisterHotKey (F17), Linux non-exclusive evdev listener, debounce & single-toggle controller
internal/tray/        fyne.io/systray applet, pure-Go PNG/ICO icons, mode notifications, Linux IPC client
internal/winui/      Pure-Go native Windows WebView2 window wrapper (Windows only)
internal/dashboard/   Loopback HTTP server, security middleware, embedded minimalist dark UI (go:embed)
internal/ipc/         Newline-delimited JSON Unix socket protocol + SO_PEERCRED peer verification (Linux)
internal/config/      JSON config load, safe-bound validation, and atomic temp+sync+rename save
internal/logutil/     Rotating file writer
tools/genrsrc/        Pure-Go x86_64 COFF .syso generator (icon + requireAdministrator manifest)
packaging/            Windows manifest, systemd unit, sleep hook, Linux install/uninstall scripts
scripts/              Cross-build and zip/tar.gz packaging scripts
```

- **Windows runtime:** Single elevated portable executable (`g15ctrl.exe`). All COM/WMI calls execute on a single OS-thread-locked goroutine (`runtime.LockOSThread`). Launching `tray` or `daemon` spawns a detached `watchdog` child process that waits on the parent handle and executes `SafeReset` if the named `CleanExitEvent` is not signaled on exit.
- **Linux runtime:** Root `systemd` daemon (`g15ctrl.service`) owns hardware access, evdev hotkey listening, and sleep/stop resets. Unprivileged `g15ctrl tray` communicates over `/run/g15ctrl/g15ctrl.sock`, verified with `SO_PEERCRED`.

---

## Hardware Interface Reference

### Windows AWCC WMI

Each call packs `uint32 arg2 = op | a1<<8 | a2<<16` and returns `uint32 argr`. Values `0xFFFFFFFF` and `0xFFFFFFFE` are treated as firmware errors.

| Method | Opcode | Access | Purpose |
| --- | --- | --- | --- |
| `Thermal_Information` | `0x02` | Read | Counts (fans, sensors, unknown, profiles — one byte each) |
| `Thermal_Information` | `0x03` | Read | Resource ID at index `a1` |
| `Thermal_Information` | `0x04` / `0x05` | Read | Temperature of sensor `a1` / RPM of fan `a1` |
| `Thermal_Information` | `0x0A` / `0x0B` / `0x0C` | Read | Balanced ID / active profile / boost of fan `a1` |
| `GetFanSensors` | `0x01` / `0x02` | Read | Sensor count / linked sensor IDs for fan `a1` |
| `Thermal_Control` | `0x01` | Write | Set profile `a1` (with read-back check) |
| `Thermal_Control` | `0x02` | Write | Set fan `a1` boost to `a2` (`0..255`, with read-back check) |
| `GameShiftStatus` | `0x02` / `0x01` | Read / Write | Read / toggle Game Shift (with before/after read-back) |

### Linux `alienware-wmi` Sysfs

- **Profiles:** `/sys/class/platform-profile/<entry>/` where `name` equals `alienware-wmi` (`choices` read at runtime; writes allowlisted strictly to `profile`). `performance` maps to `ProfileGMode` (`0xAB`) as a single G-Mode control.
- **Telemetry & Boost:** `/sys/class/hwmon/<entry>/` where `name` equals `alienware_wmi` (`temp*_input`, `fan*_input`, `fan*_boost`).

---

## Local Dashboard Security Model

Opened on demand from the tray (**Open Dashboard**). Built with plain embedded HTML, CSS, SVG, and JavaScript (`go:embed`) with zero external fonts, CDNs, or outbound requests.

| Control | Implementation |
| --- | --- |
| **Network binding** | Ephemeral loopback only (`127.0.0.1:0`) |
| **Session auth** | 32-byte CSPRNG hex token, constant-time compare (`?token=` on `/`, `X-G15Ctrl-Token` on `/api/*`) |
| **DNS rebinding / CSRF** | Exact `Host` match (`127.0.0.1:<port>`) and strict `Origin` check on mutating requests |
| **Response headers** | `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY` |
| **Idle shutdown** | Automatically closes HTTP listener after `5 min` of inactivity (or on tray quit) |

Endpoints: `GET /api/status` · `POST /api/profile` (rate-limited) · `POST /api/gmode` (3 s cooldown) · `POST /api/reset` (bypasses rate limits) · `GET /api/curve` · `POST /api/curve` (validated & rate-limited).

---

## Installation & Usage

### Windows (Portable)

Extract `g15ctrl-<version>-windows-amd64.zip` to any folder. The embedded manifest requests UAC elevation (`requireAdministrator`). Double-clicking `g15ctrl.exe` opens the native G15Ctrl desktop window (WebView2 — no browser tab, no console window) and runs the tray applet in the background. Closing the window hides back to the tray; clicking the tray icon option or launching `g15ctrl.exe` again brings the window to the front.

```powershell
# Launch system tray (watchdog, power monitor, F17 hotkey, and native window launcher)
.\g15ctrl.exe tray

# CLI commands
.\g15ctrl.exe status               # Active profile, Game Shift, temps, RPM, boost, charge mode
.\g15ctrl.exe mode balanced        # battery, quiet, balanced, performance, custom, gmode, or hex ID (e.g. 0xA0)
.\g15ctrl.exe charge               # Show battery charging mode, custom thresholds, and battery %
.\g15ctrl.exe charge adaptive      # adaptive, always-ac, express, standard, or custom <start> <stop>
.\g15ctrl.exe gmode on             # on, off, or toggle
.\g15ctrl.exe reset                # Clear boost to 0 and restore Balanced (0xA0)
.\g15ctrl.exe probe                # Read-only hardware discovery report
.\g15ctrl.exe probe --keys         # Capture Fn+F9 virtual key code (--seconds N)
.\g15ctrl.exe diagnostics          # Sanitized troubleshooting report (no serials/paths/usernames)
.\g15ctrl.exe autostart status     # on, off, or status (opt-in Task Scheduler task)
.\g15ctrl.exe daemon               # Run headless background safety/telemetry daemon
.\g15ctrl.exe version              # Print version string
```

> **Start at logon (opt-in, off by default):** `g15ctrl.exe autostart on` refuses to register unless the executable resides inside `Program Files` or `Program Files (x86)`.

### Linux

Extract `g15ctrl-<version>-linux-amd64.tar.gz` and install the systemd service:

```sh
tar -xzf g15ctrl-<version>-linux-amd64.tar.gz
cd g15ctrl-<version>-linux-amd64
sudo ./install-linux.sh
```

Launch the unprivileged tray client:

```sh
g15ctrl tray
```

Uninstall cleanly (add `--purge` to also remove `/etc/g15ctrl`):

```sh
sudo ./uninstall-linux.sh
```

---

## Configuration

Stored at `g15ctrl.json` beside the executable (Windows) or `/etc/g15ctrl/config.json` (Linux). Writes are validated and replaced atomically (`temp` → `fsync` → `rename`).

```json
{
  "failsafe_cpu_c": 95,
  "failsafe_gpu_c": 87,
  "failsafe_release_offset_c": 8,
  "gmode_key_code": 0,
  "start_at_logon": false,
  "curve": {
    "enabled": false,
    "points": [
      { "temp_c": 45, "boost": 0 },
      { "temp_c": 60, "boost": 25 },
      { "temp_c": 75, "boost": 60 },
      { "temp_c": 85, "boost": 100 }
    ]
  }
}
```

| Key | Default | Valid Range | Notes |
| --- | --- | --- | --- |
| `failsafe_cpu_c` | `95` | `[75, 100]` | CPU °C threshold held for `3 s` |
| `failsafe_gpu_c` | `87` | `[70, 95]` | GPU °C threshold held for `3 s` |
| `failsafe_release_offset_c` | `8` | `[3, 15]` | °C below both limits required to release |
| `gmode_key_code` | `0` | `>= 0` | `0` uses platform default (`0x80` Windows, `701` Linux) |
| `start_at_logon` | `false` | boolean | Windows Task Scheduler opt-in |
| `curve.points` | 4 points | `>= 2` points | Strictly increasing `temp_c` in `[20, 110]`, non-decreasing `boost` in `[0, 255]` |

---

## Known Limits & Recovery

### Known Limits
- **No keyboard RGB / AlienFX:** No `VID_187C` controller exists on this Dell G15 5530.
- **G-Mode behaviour:** On Dell G-Series firmware, G-Mode may primarily adjust fan curves rather than guarantee higher sustained performance.
- **Linux G-Mode control:** `performance` and G-Mode are the same firmware profile; G15Ctrl exposes one toggle.
- **AWCC coexistence:** Close AWCC on Windows before making changes; G15Ctrl stays read-only while AWCC runs.

### Recovery
1. Run `g15ctrl reset` as Administrator (Windows) or root (Linux).
2. If force-killed on Windows, the detached watchdog automatically restores `boost=0` and **Balanced** within ~3–5 s.
3. On Linux, stopping `g15ctrl.service` executes `ExecStopPost=/usr/local/bin/g15ctrl reset`.
4. If firmware ever becomes unresponsive, shut down the laptop completely and perform a cold boot.

---

## Building from Source

Requires Go `1.27+` only (`CGO_ENABLED=0`, no C compiler or Visual Studio). The Windows icon and `requireAdministrator` manifest are compiled into a temporary COFF `.syso` file at build time by `tools/genrsrc`, keeping `go test ./cmd/g15ctrl` unprivileged.

```powershell
# Windows: cross-build both targets & create portable zip
.\scripts\build.ps1
.\scripts\package-windows.ps1 -Version 1.0.0
```

```sh
# Linux / macOS: cross-build both targets & create tar.gz
./scripts/build.sh
./scripts/package-linux.sh 1.0.0
```

### Direct & Indirect Dependencies

| Module | Version | License | Purpose |
| --- | --- | --- | --- |
| `fyne.io/systray` | `v1.12.2` | Apache-2.0 | Cross-platform system tray icon & menu |
| `github.com/go-ole/go-ole` | `v1.3.0` | MIT | Windows COM/WMI bindings (no CGo) |
| `github.com/jchv/go-webview2` | `v0.0.0-20260205173254-56598839c808` | MIT | Pure-Go native Windows WebView2 window (no CGo) |
| `github.com/jchv/go-winloader` | `v0.0.0-20250406163304-c1995be93bd1` | ISC | In-memory PE loader for embedded `WebView2Loader.dll` |
| `github.com/godbus/dbus/v5` | `v5.1.0` | BSD-2-Clause | Pure-Go DBus transport for Linux tray |
| `golang.org/x/sys` | `v0.15.0` | BSD-3-Clause | OS primitives (mutex, tokens, Toolhelp32) |

---

## License

MIT License — see [LICENSE](LICENSE).

## Non-Affiliation Notice

G15Ctrl is an independent open-source project and is not affiliated with, sponsored by, or endorsed by Dell Technologies Inc. or Alienware. All product names and trademarks are the property of their respective owners.
