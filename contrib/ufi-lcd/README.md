# ufi-lcd

LCD dashboards and call screen for the 128x128 panel of the HM-MIFIB-V18 (mifid) and similar UFI dongles.
A Go daemon draws eight dashboards (clock, mobile network, addresses and power, system, Wi-Fi QR, air quality,
cell tower, LTE signal), the boot animation, and the incoming/active call screen. While it runs it replaces the stock
`lcd-dashboard`, `lcd-control` and `pwrkey-monitor`.

Based on **kstick-router** (MIT, see `overlay/usr/share/doc/ufi-lcd/NOTICE` and `src/LICENSE.kstick-router`).
Formerly `kstick-lcd`; `overlay/etc/uci-defaults/90-ufi-lcd-migrate` moves the old settings and removes the old files.

## Layout

* `src/` Go sources (go 1.24, `rsc.io/qr` vendored under `third_party`). Build for the device:
  `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ufi-lcd .`
* `overlay/` files for the root of the image or the router: init scripts (`ufi-lcd`, `ufi-lcd-logo`), the early splash
  (`lib/preinit/02_ufi_lcd_splash`), UCI defaults, the LuCI page (*System, UFI LCD*) with its ACL, the migration script.

Not wired into the image build yet: install the built binary as `/usr/sbin/ufi-lcd` and enable `ufi-lcd` and `ufi-lcd-logo`.

## What it shows besides the dashboards

* **Calls.** The call screen reads two files, both rewritten and touched every second while a call lives (a file older
  than 15 s counts as "no call"): `/tmp/ufivoice/call.json` from `ufi-voiced` (calls on the mobile network) and
  `/tmp/ufivoice/call-ims.json` from `ufi-call-state` (calls through `imsd`, VoLTE). `ufi-voiced` deletes `call.json`
  whenever the modem has no call, which is why VoLTE calls use their own file.
* **VoLTE.** `volte.go` reads `/var/run/imsd/status.json`. It counts only while the `imsd` process exists. The top bar
  shows `VoLTE` instead of `4G`, and the network dashboard shows a green `VoLTE` pill.

## Single instance

The dashboards process takes an exclusive lock on `/var/run/ufi-lcd.lock`. A second copy (started by hand, by a stale
init script, or next to the stock `lcd-dashboard`) exits at once instead of drawing over the first one. The boot
animation (`--boot`) and the early splash (`--splash`) do not take the lock.
