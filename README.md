# Steam Game Display

A lightweight, native-looking widget that displays the **official Steam library
banner** of your currently running Steam game—automatically and in real time.

Designed for **second monitors, PC case sensor panels (mini/banner displays),
and OBS streaming overlays**.

---

## Screenshots

|              **Idle (No game running)**              |        **In-Game (*Streets of Rage 4*)**        |            **In-Game (*Crypt of the NecroDancer*)**            |
|:----------------------------------------------------:|:-----------------------------------------------:|:--------------------------------------------------------------:|
| ![Default display](/screenshots/default-display.png) | ![SoR 4 display](/screenshots/sor4-display.png) | ![Crypt of Necrodancer display](/screenshots/cotn-display.png) |

---

## Key Features

* **1:1 Steam Library Authenticity:** Renders the exact banner layout,
  background, and game logo just like in the Steam client.
* **Zero Configuration & No API Keys:** Works completely offline using your
  local Steam installation and cached library assets.
* **Real-Time Updates:** Uses WebSockets to switch banners the instant you
  launch or close a game.
* **System Tray Integration:** Quick access to the overlay URL.
* **Cross-Platform:** Runs natively on Windows, Linux, and macOS.

---

## Quick Start

### 1. Run the App

* **Pre-built binaries:** Download the latest release for your OS from the
  Releases page and run it.
* **Build from source:**
  * **Windows:**
    ```bash
    go build -ldflags "-H=windowsgui"
    ```
  * **Linux / macOS:**
    ```bash
    go build
    ```
  *(On Debian/Ubuntu, install `libgtk-3-dev` and `libayatana-appindicator3-dev`
  first; Linux Mint also requires `libxapp-dev`.)*

### 2. Display the Banner

Once started, the app runs a local web server on port `3000`
(`http://localhost:3000`).

* **For OBS Studio (Stream Overlay):**
  1. Add a new **Browser** source.
  2. Set the URL to `http://localhost:3000`.
  3. Set the desired banner width and height (e.g., `1920x620` to match Steam's
     native hero aspect ratio).
* **For a Secondary / PC Case Banner Display:**
  Open `http://localhost:3000` in your browser, move it to your secondary
  screen, and press `F11` for fullscreen.

  *Tip for Chrome/Edge kiosk mode on a specific monitor:*
  ```bash
  chrome.exe --window-position=1920,0 --kiosk http://localhost:3000/
  ```
  *(Replace `1920,0` with the top-left coordinates of your target display.)*

---

## How It Works

1. On startup, the backend reads Steam's local `appcache/appinfo` database to
   load game titles and banner layout data.
2. It monitors the active Steam process/registry (`RunningAppID`) and pushes
   updates to connected clients via WebSockets (`/socket`).
3. Banner images are served directly from Steam's `appcache/librarycache`
   folder. If a game lacks a custom logo, its title is displayed cleanly
   instead.

---

## Disclaimer

Steam is a trademark and/or registered trademark of Valve Corporation. This
project is not affiliated with or endorsed by Valve Corporation.
