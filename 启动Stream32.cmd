@echo off
REM ============================================================
REM  Stream32 for waveshare ESP32-P4 7  -  one-click launcher
REM
REM  Double-click this file. It will:
REM    1. Start a local catalog server on port 8000
REM    2. Set the two catalog override variables
REM    3. Launch the Electron desktop app
REM
REM  NOTE: the desktop project must live on an ASCII-only path.
REM  Electron fails to start when its app directory contains
REM  non-ASCII characters, so this script refuses to run from one.
REM
REM  (ASCII-only on purpose: .cmd files are read with the OEM
REM   code page, so non-ASCII comments corrupt the batch file.)
REM ============================================================
setlocal

set "DESKTOP_DIR=%~dp0desktop"
set "CATALOG_DIR=%~dp0boards\dist"
set "ELECTRON_EXE=%DESKTOP_DIR%\node_modules\electron\dist\electron.exe"

REM Some environments set this, which makes Electron run as Node and
REM fail with "Cannot read properties of undefined (reading 'getVersion')".
set "ELECTRON_RUN_AS_NODE="

REM Electron 43 requires Windows 10 22H2 (build 19045+). This project pins
REM Electron 28 so it also runs on LTSC 2021 / 21H2 (build 19044).
if not exist "%ELECTRON_EXE%" (
  echo [ERROR] Electron not found: %ELECTRON_EXE%
  echo.
  echo Install it first:
  echo     cd desktop
  echo     pnpm install
  echo     node node_modules\electron\install.js
  echo     node tools\hoist-electron-deps.js
  pause
  exit /b 1
)

echo [1/3] Starting local catalog server at http://127.0.0.1:8000 ...
start "Stream32 catalog" /min cmd /c "cd /d "%CATALOG_DIR%" && python -m http.server 8000 --bind 127.0.0.1"
timeout /t 2 /nobreak >nul

echo [2/3] Setting board catalog overrides ...
set "STREAM32_BOARD_CATALOG_URL=http://127.0.0.1:8000/catalog-v1.json"
set "STREAM32_BOARD_ASSET_BASE_URL=http://127.0.0.1:8000/"

echo [3/3] Launching Stream32 desktop app ...
cd /d "%DESKTOP_DIR%"
start "" "%ELECTRON_EXE%" .

echo.
echo Started. If no window appears, check the system tray icon.
echo Closing this window does NOT stop the app; quit it from the tray.
timeout /t 5 /nobreak >nul
endlocal
