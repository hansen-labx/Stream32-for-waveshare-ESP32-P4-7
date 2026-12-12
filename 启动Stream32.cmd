@echo off
REM ============================================================
REM  Stream32 for waveshare ESP32-P4 7  -  one-click launcher
REM
REM  Double-click this file. It will:
REM    1. Prepare an ASCII-only runtime copy of desktop\
REM    2. Start a local catalog server on port 8000
REM    3. Set the catalog override variables
REM    4. Launch the Electron desktop app
REM
REM  Three things this script works around, all verified by hand:
REM
REM  1. NON-ASCII PATH. Electron refuses to start when its app
REM     directory contains non-ASCII characters (this workspace
REM     path has Chinese), exiting 0x80000003 before any JS runs.
REM     So the app always runs from %LOCALAPPDATA%\Stream32Runtime,
REM     which mirrors the repo layout (desktop\ + assets\) because
REM     main.js resolves the tray icon as ..\..\assets\icon.ico.
REM
REM  2. ELECTRON VERSION. Electron 43 needs Windows 10 22H2
REM     (build 19045+). Electron 28 runs on LTSC 2021 (19044).
REM
REM  3. PNPM DEPENDENCIES. electron-updater's transitive deps are
REM     not resolvable by Electron's require() under pnpm's symlink
REM     layout, giving "Cannot find module 'fs-extra'". They are
REM     hoisted to node_modules\ top level by the helper script.
REM
REM  (ASCII-only on purpose: .cmd files are read with the OEM
REM   code page, so non-ASCII comments corrupt the batch file.)
REM ============================================================
setlocal

set "SOURCE_DIR=%~dp0desktop"
set "RUNTIME_DIR=%LOCALAPPDATA%\Stream32Runtime"
set "CATALOG_DIR=%~dp0boards\dist"
set "ELECTRON_EXE=%RUNTIME_DIR%\desktop\node_modules\electron\dist\electron.exe"

REM Some environments set this, which makes Electron run as Node and fail
REM with "Cannot read properties of undefined (reading 'getVersion')".
set "ELECTRON_RUN_AS_NODE="

if not exist "%SOURCE_DIR%\package.json" (
  echo [ERROR] desktop\package.json not found next to this script.
  pause
  exit /b 1
)

if not exist "%SOURCE_DIR%\node_modules\electron\dist\electron.exe" (
  echo.
  echo [ERROR] Electron is not installed in desktop\node_modules.
  echo.
  echo First-time setup, run these once:
  echo     cd desktop
  echo     pnpm install
  echo     node node_modules\electron\install.js
  echo     node tools\hoist-electron-deps.js
  echo.
  pause
  exit /b 1
)

echo [1/4] Preparing runtime copy at %RUNTIME_DIR% ...
if not exist "%RUNTIME_DIR%\desktop" mkdir "%RUNTIME_DIR%\desktop"

REM Mirror sources only; node_modules is copied once and then reused so a
REM restart does not spend minutes copying a thousand packages again.
robocopy "%SOURCE_DIR%" "%RUNTIME_DIR%\desktop" /E /NFL /NDL /NJH /NJS /NP /XD node_modules build >nul

if not exist "%RUNTIME_DIR%\desktop\node_modules" (
  echo       Copying node_modules once, this takes a while ...
  robocopy "%SOURCE_DIR%\node_modules" "%RUNTIME_DIR%\desktop\node_modules" /E /NFL /NDL /NJH /NJS /NP >nul
)

REM main.js looks for the tray icon at <app>\..\..\assets, so assets must sit
REM beside desktop\ , not inside it.
if not exist "%RUNTIME_DIR%\assets" mkdir "%RUNTIME_DIR%\assets"
if exist "%~dp0assets\icon.ico" copy /y "%~dp0assets\icon.ico" "%RUNTIME_DIR%\assets\icon.ico" >nul
if exist "%~dp0assets\logo.png" copy /y "%~dp0assets\logo.png" "%RUNTIME_DIR%\assets\logo.png" >nul

if not exist "%ELECTRON_EXE%" (
  echo [ERROR] Runtime Electron missing at %ELECTRON_EXE%
  pause
  exit /b 1
)

echo [2/4] Starting local catalog server at http://127.0.0.1:8000 ...
start "Stream32 catalog" /min cmd /c "cd /d "%CATALOG_DIR%" && python -m http.server 8000 --bind 127.0.0.1"
timeout /t 2 /nobreak >nul

echo [3/4] Setting board catalog overrides ...
set "STREAM32_BOARD_CATALOG_URL=http://127.0.0.1:8000/catalog-v1.json"
set "STREAM32_BOARD_ASSET_BASE_URL=http://127.0.0.1:8000/"

echo [4/4] Launching Stream32 ...
cd /d "%RUNTIME_DIR%\desktop"
start "" "%ELECTRON_EXE%" .

echo.
echo Started. If no window appears, check the system tray icon.
echo Closing this window does NOT stop the app; quit it from the tray.
timeout /t 5 /nobreak >nul
endlocal
