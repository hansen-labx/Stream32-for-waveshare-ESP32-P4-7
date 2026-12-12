# Stream32 port — Waveshare ESP32-P4-WIFI6-Touch-LCD-7B(-C)

Board profile that runs Stream32 on the Waveshare 7" 1024×600 MIPI-DSI
capacitive-touch board (ESP32-P4 + ESP32-C6, 32 MB flash / 32 MB PSRAM).

## Status

- ✅ Compiles and boots on the actual board (silicon rev **v3.2**)
- ✅ MIPI-DSI panel (EK79007) + GT911 touch initialized
- ✅ Stream32 hello handshake over UART0 (CH343 bridge, COM6)
- ✅ Touch events delivered (`{"type":"touch",...}`)
- ✅ Fast USB 2.0 CDC-ACM link ("Stream32 Waveshare 7B") also enabled

## ⚠️ Critical: ESP-IDF version

This board ships **ESP32-P4 rev v3.2**. **ESP-IDF 5.4.x cannot boot it** —
it resets in a `CHIP_LP_WDT_RESET` loop right after `pmu_param: hp_cali_dbias`.
The factory firmware was built with **IDF 5.5.6**. Use **IDF 5.5.1+**
(5.5.6 was used here). Key config: `CONFIG_ESP32P4_REV_MIN_300=y`.

## Windows build note

ESP-IDF's Windows toolchain cannot handle non-ASCII include paths, so the
workspace path `D:\DeepSeek\ESP32开发` breaks the build (`sdkconfig.h: No such
file`). Build from an ASCII path instead:

- `D:\s32build` — physical copy of the repo (build target)
- `build55.ps1` — syncs this profile into `D:\s32build` and builds with IDF 5.5.6
- `idf_env55.ps1` / `idf_env.ps1` — environment activation helpers

To rebuild: `Set-ExecutionPolicy -Scope Process Bypass; & 'D:\DeepSeek\ESP32开发\build55.ps1'`

## What was added / changed vs the Elecrow P4 profile

- `firmware/components/waveshare_bsp/` — vendored Waveshare BSP **v2.0.0**
  (the v3.x BSP needs IDF ≥5.5 and a different LVGL adapter). v2 uses the same
  `esp_lvgl_port` API as Stream32's shared deck component.
- `stream32_bsp_adapter.c` — bridges Waveshare's BSP to Stream32's BSP
  contract (lock/unlock, awake, brightness, invert, rotation/flip, raw touch).
- `bsp_display_get_panel()` added to the vendored BSP for invert control.
- `sdkconfig.defaults` — 32 MB flash/PSRAM, rev3, console off, TinyUSB CDC.
- `partitions.csv` — 4 MB app, nvs past app, ~12 MB `deck` pool.
- `board.json` — board id `waveshare-esp32-p4-wifi6-touch-lcd-7b`.
- UART0 TX/RX = GPIO37/38 (CH343 bridge), USB 2.0 HS = CDC-ACM.

## Flashing

Merged image (offset 0x0): `boards/dist/waveshare-esp32-p4-wifi6-touch-lcd-7b-0.1.0.bin`

```powershell
python -m esptool --chip esp32p4 --port COM6 --baud 921600 write_flash 0x0 <image>
```

Original factory firmware backed up to `D:\DeepSeek\ESP32开发\firmware-backup-COM6-20261212.bin`
(restore with the same command, offset 0x0).

## Desktop app

The app downloads its catalog from GitHub, which does not list this custom
board. A local released-format catalog was generated at
`boards/dist/catalog-v1.json` (contains this board + correct image SHA-256).
Run the app from source with dev overrides pointing at it, e.g.:

```powershell
$env:STREAM32_BOARD_CATALOG_URL = 'http://127.0.0.1:8000/catalog-v1.json'
$env:STREAM32_BOARD_ASSET_BASE_URL = 'http://127.0.0.1:8000/'
```

(serve `boards/dist/` over HTTP). The overrides are only honored when the app
is **not** packaged (`!app.isPackaged`), i.e. running from source. First run
`npm ci` then `npm start` in `desktop/`.
