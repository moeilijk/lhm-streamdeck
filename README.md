# Libre Hardware Monitor Stream Deck Plugin

---

![alt text](images/demo.gif "Stream Deck Plugin Demo")

> The plugin now talks to [Libre Hardware Monitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) over its HTTP bridge.

**Requirements:** Windows 10 or later, Libre Hardware Monitor 0.9.5 or later, Stream Deck software 7.1 or later. The Dial Carousel action needs a device with a dial and a touch strip, such as the Stream Deck+. On Linux the plugin runs in [OpenDeck](https://github.com/nekename/OpenDeck), see [Linux (OpenDeck)](#linux-opendeck).

## Motivation

I wanted a local, open replacement for Stream Deck hardware monitoring without leaning on commercial tooling that did not fit my constraints. This fork keeps Shayne's original hwinfo plugin workflow while swapping the backend for Libre Hardware Monitor, adding multi-machine monitoring, and documenting the refreshed setup.

## Configuring Libre Hardware Monitor

1. Install Libre Hardware Monitor **v0.9.5 or newer**.
   v0.9.5+ is required to avoid WinRing0 driver warnings and missing tiles after LHM restarts/updates.

   > **Note:** The stable 0.9.5.0 release may crash on startup due to a [DiskInfoToolkit bug](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/issues/2148) when unpartitioned drives are present. If affected, use a nightly build from [GitHub Actions](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/actions) that includes the fix.

    ![alt text](images/winget-lhm.gif "winget install LibreHardwareMonitor.LibreHardwareMonitor")
2. Launch `LibreHardwareMonitor.exe`.

    ![alt text](images/librehardwaremonitor-exe.png "LibreHardwareMonitor.exe")
3. Open `Options -> Remote Web Server...`.
4. Check **Active**, set the port to `8085`, and set **Listen IP** to `0.0.0.0` (recommended) or your local IP.
   Both options expose the web server on your network. Use firewall rules to prevent external access if you only want
   local-only access.

    ![alt text](images/lhm-web-config.gif "LibreHardwareMonitor Web Config")
5. Select **Run** to enable the server.
6. Check the top 4 options to set lhm to autorun on startup.

    ![alt text](images/run-on-startup.gif "LibreHardwareMonitor startup")
7. Verify things are working by opening [http://127.0.0.1:8085/data.json](http://127.0.0.1:8085/data.json). If you chose
   a specific local IP, you can also use that IP in the URL. Keep Libre Hardware Monitor running while you use the Stream
   Deck action.

8. Keep **LHM -> Options -> Update Interval** in sync with the plugin settings tile.
   The plugin does not change LHM's update interval automatically.
   Default in both places is **1s**.

    ![alt text](images/updateinterval.png "LHM Update Interval")

## Install and Setup the Plugin

1. Install the plugin from the [Elgato Marketplace](https://marketplace.elgato.com/product/libre-hardware-monitor-af576388-8cbb-4d59-bdec-206dc3f4168e), or download the latest pre-compiled plugin

    [Plugin Releases](../../releases)

    A new version is on GitHub first. The Marketplace follows once Elgato has reviewed it.

    > When upgrading, first uninstall: within the Stream Deck app choose "More Actions..." (bottom-right), locate "Libre Hardware Monitor" and choose "Uninstall". Your tiles and settings will be preserved.

2. Double-click to install the plugin

3. Choose "Install" when prompted by Stream Deck

    ![alt text](images/streamdeckinstall.png "Stream Deck Plugin Installation")

4. Locate the actions under the "Libre Hardware Monitor" category in the action list

    ![alt text](images/streamdeckactionlist.png "Stream Deck Action List")

5. The plugin includes six actions:
   - **Libre Hardware Monitor** for a single reading tile
   - **Composite Dashboard** for 2–4 readings on one key
   - **Derived Metric** for formulas across 2–8 readings
   - **Dial Carousel** for a list of tiles on a Stream Deck+ dial
   - **Clock** for the local time, the weekday and the date
   - **Settings** for source profiles, polling, the global threshold library, and default tile appearance

6. Drag the action you want from the list to a tile in the canvas area

    ![alt text](images/dragaction.gif "Drag Action")

    > This recording was made with an earlier version of the plugin, which had one action under "Custom".

7. Configure the action to display the sensor reading you wish

    ![alt text](images/configureaction.png "Configure Action")

   The sensor picker supports **search**, **category filtering**, and **favorites**:
   - Use the search field to filter sensors by name.
   - Use the category dropdown to narrow down to a specific sensor group.
   - Save frequently used sensor/reading combinations as favorites with **Save Current**, then reload them from the favorites dropdown.

### Linux (OpenDeck)

A separate `com.moeilijk.lhm-linux-X.Y.Z.streamDeckPlugin` is published alongside the Windows release for [OpenDeck](https://github.com/nekename/OpenDeck) users, on [Plugin Releases](../../releases) only. Install it the same way. On Linux the sensor data comes from [lhm-companion](https://github.com/moeilijk/lhm-companion), which the package brings along: for a source profile on the local machine the plugin uses a companion that already listens on that port, and starts its own when there is none. A profile for another machine points to the lhm-companion endpoint there.

### Multi-machine source profiles

The plugin can monitor more than one Libre Hardware Monitor endpoint at the same time.

- Use the **Settings** action to create a source profile for each machine you want to monitor.
- Give each profile a name plus host/port so you can switch between local and remote systems cleanly.
- Set a **Default Source** for new tiles.
- With more than one source profile, the Libre Hardware Monitor, Composite Dashboard, Derived Metric and Dial Carousel actions have a **Source** section in their Property Inspector. **Tile source** there moves the tile to another machine: every sensor on it becomes the same sensor on that machine. A Composite or Derived tile that reads more than one machine shows `Mixed`.
- **Source filter** chooses the machine whose sensors the Sensor list shows. It does not change the tile until you pick a sensor from that list. It stands above **Find** and **Category**, under the heading of the sensors.
- A source that cannot be reached has `(unavailable)` after its name. The Property Inspector of a tile on such a source shows the plugin error with **Tile source** above it, so the tile can be moved to a machine that is there.

This is the main workflow for multi-machine Libre Hardware Monitor setups.

### lhm-companion (Linux sensors)

For Linux machines, use [lhm-companion](https://github.com/moeilijk/lhm-companion) — a lightweight bridge that exposes Linux sensor data (`/sys/class/hwmon`, CPU load, memory, network, storage, NVIDIA GPU) as a `data.json` endpoint in the exact format Libre Hardware Monitor produces. Add a source profile in the plugin settings pointing to the Linux machine's IP and port; all sensor tiles work without any plugin modifications.

### Composite Dashboard tile

The **Composite Dashboard** action displays 2–4 sensor readings on a single Stream Deck key, each with its own graph. Drag it to a tile from the action list.

In its Property Inspector:

- **Slots** – choose how many readings to display (2, 3, or 4).
- Per slot, the sections of the standard tile for one reading:
  - **Sensor / Reading** – select the sensor and reading to display. **Find** and **Category** above the slots filter the sensor lists.
  - **Label** – optional custom label. Leave it blank to use the reading name.
  - **Favorites** – save the reading of the slot as a favorite, or put a saved favorite in the slot.
  - **Display** – title and value size, **Unit** with its size, offset and color, **Value offset**, **Display** (follow the key, or `Both`, `Graph only`, `Text only` for this slot), graph height, line thickness, **Graph style**, text stroke, the colors, **Title Text** and **Fill alpha** (graph fill transparency, 0–100).
  - **Scale** – **Range**, Min/Max and **Graph Unit**, with **Format** and **Divisor** under **Advanced**.
  - **Thresholds** and **Global Thresholds** – each slot has its own threshold list with the full feature set of the standard tile. A slot threshold only affects the graph area of that slot. Its alert text is drawn under the value of the slot.
- **Whole Key** – what holds for the key as a whole:
  - **Display** – **Line spacing**, **Display** (`Both`, `Graph only`, `Text only`), **Condensed font** and **Text backdrop**.
  - **Timing & Smoothing** – **Update every**, **Smoothing**, **Waiting title**, **Idle title** and **Idle after**.
  - **Scale** – **Reset on press** resets the recorded MIN/MAX of every slot.
  - **Alert Snooze** – the snooze presets a key press steps through.

The options work as described under [Display options](#display-options-standard-tile).

Graphs are composited with lighten blending so overlapping areas remain readable. Text is drawn as an overlay on top.

### Derived Metric tile

The **Derived Metric** action combines 2–8 sensor readings into one computed value on a single key.

In its Property Inspector:

- **Tile source / Source filter** – see [Multi-machine source profiles](#multi-machine-source-profiles). Both appear with more than one source profile.
- **Formula** – select **sum**, **average**, **max**, **min**, **delta**, or **pct**.
- **Slots** – choose how many readings participate in the formula (2–8, `delta` uses 2).
- **All sensors** – set every slot to the same sensor in one step.
- Per slot:
  - **Sensor / Reading** – choose the input reading. **Find** and **Category** above filter the sensor lists.
  - **Favorites** – save the reading of the slot as a favorite, or put a saved favorite in the slot.
  - **Scale** – **Graph Unit** normalizes the slot reading before the formula runs, **Divisor** under **Advanced** divides it.
- **Presets** – save and reload derived metric setups so common formulas can be reused quickly.
- **Display**, **Timing & Smoothing**, **Scale**, **Alert Snooze**, **Thresholds** and **Global Thresholds** – the sections of the standard tile, for the computed value. They work as described under [Display options](#display-options-standard-tile) and [Threshold alerts](#threshold-alerts). **Title Text** under **Display** sets the color of the title, and **Reset on press** resets the recorded MIN/MAX of every slot.

### Plugin Settings tile

The **Settings** action (found under "Libre Hardware Monitor" in the action list) provides a dedicated tile for plugin-wide configuration. Drag it to any free tile on the canvas.

In its Property Inspector you can set:

- **Profile** – select which source profile you are editing.
- **Add / Delete** – manage multiple source profiles for different machines.
- **Name** – choose a friendly label for the selected source profile.
- **Host** – the IP address or hostname where that profile's endpoint is running.
- **Port** – the port the selected source profile listens on (default: `8085`).
- **Default Source** – choose which profile new tiles should use by default.
- **Interval** – how often the plugin polls LHM for new data (`250ms` to `10s`, default: `1s`).
- **Tile Appearance** – default background and text colors for all sensor tiles.
- **Global Thresholds** – thresholds that are defined once and apply to every matching tile, see [Threshold alerts](#threshold-alerts).

Changes to a profile's Host and Port take effect immediately; tiles that target that source reconnect automatically.

### Stream Deck+ Dial Carousel

The **Dial Carousel** action turns a single dial into a scrollable list of tiles. Rotate the dial to cycle through the pages, press the dial to toggle an overview, and tap the touch strip to acknowledge or snooze an active alert (the same as pressing a key). It is built on the Stream Deck `Encoder` controller and was tested on the Stream Deck +. Any Stream Deck device that exposes a dial with a touch strip can use it.

In its Property Inspector:

- **Pages** – add, reorder, and remove pages. The selected page is the one shown on the device.
- **Add tile** – adds a page that is a tile of the chosen kind: a reading, a **Composite Dashboard**, a **Derived Metric** or a **Clock**. Select a page in the list and the Property Inspector of that tile opens below the list, with the sections it has on a key.
- **Bulk Add** – create many pages at once by rule (all readings on a sensor, a numbered set such as all CPU cores, or the same reading across matching sensors), with a live preview, individual deselect, and a name template (tokens `%n` number, `%r` reading, `%s` sensor).
- **Derived** – add a Derived Metric page from a preset. The list holds the presets saved in the Property Inspector of a **Derived Metric** tile. The page gets its own copy of the preset under the name of the preset, so changing or deleting the preset later leaves the page as it is. The formula and its readings can be changed on the page itself.
- Dial-wide:
  - **Default view** – start in `Fullscreen` or `Overview`.
  - **Overview style** – `Stacked` (full-width strips) or `Carousel` (cards).
  - **Overview pages** – show up to `3` cards/strips, or cap to `2` for larger, more legible previews.
  - **Indicator** – page indicator style (`Auto`, `Dots`, `Count`, `Off`), colour, size, and whether to show it in fullscreen.
  - **Separator** – width and colour of the divider drawn between adjacent dials.
  - **Reverse dial** – flip the rotation direction.

Each new page is given a distinct default colour from a palette so the list is easy to scan, and a page's graph history is preserved when you edit its settings.

### Clock tile

The **Clock** action shows the local time of the computer with the weekday above it and the date below it. It needs no sensor source and keeps running while Libre Hardware Monitor is stopped. In its Property Inspector:

- **Language** – the language of the weekday and the month. The list holds the languages the plugin's font can draw, 31 at the moment, each under its own name. A key shows English until a language is chosen.
- **Time format** – `24 hour`, or `12 hour` with AM/PM next to the date.
- **Colon** – `Slow fade` fades the colon out and in over eight seconds, `Static` keeps it lit.
- **Display** – **Condensed font**, **Text backdrop**, **Text stroke**, and the colors of the background, the time and the date.

### Display options (standard tile)

The standard **Libre Hardware Monitor** tile has a **Display** section in its Property Inspector:

- **Display** – choose what renders on the tile: `Both` (graph + text), `Graph only`, or `Text only`.
- **Graph height** – render the graph in the bottom N% of the tile (10–100). Leaves the top area clear for large text or a clean background.
- **Line thickness** – width of the highlight stroke at the current value position (1–4 px).
- **Graph style** – `Classic` is the filled graph the plugin has always drawn and stays the default. `Soft` draws a smoothed curve in the highlight colour with a fill in the foreground colour that fades toward the bottom. `Soft spectrum` draws the same curve over a fixed green, yellow and red gradient that the curve cuts off. The colours show the position within the graph range and say nothing about safe limits for the hardware. The soft styles smooth only the drawing (a five-sample filter, three pixels per reading, so a tile shows about 24 readings). The value on the tile and the alerts keep using the real readings.
- **Unit** – where the unit of the reading goes. `Next to value` is the default (`1500 RPM` on one line). `Below value` draws the unit as its own element under the value, with its own **Unit size**, **Unit offset** and **Unit color**, so a large value can sit above a small unit. `Hidden` leaves the unit out. With a **Format** set, the format output is shown as typed, so leave the unit out of the format when the unit is below or hidden. While an alert shows its text, that text takes the place of the unit.
- **Value offset** / **Unit offset** – move the value or the unit up or down, in steps of half a pixel.
- **Line spacing** – distance between the lines of a multi-line value (a format such as `%.0f\nRPM`) as a multiple of the font's line height, and between the value and a unit below it.
- **Condensed font** – draws the title, value, unit and alert text in Roboto Condensed Bold instead of DejaVu Sans Bold. More characters fit on a tile.
- **Text backdrop** – draws a soft oval in the stroke colour (the background colour when none is set) behind the text, which keeps it readable on a busy graph.
- **Text stroke** – draws a configurable-colour outline around the title and value labels.
- **Update every** – override the global poll interval for this tile only (`Use global`, `1s`, `2s`, `5s`, `10s`, `30s`, `60s`).
- **Smoothing** – EMA factor α (0.1–1.0). `1.0` = no smoothing. Threshold evaluation always uses the raw unsmoothed value, so alert accuracy is not affected.
- **Waiting title** – shows the title of the tile, fitted to the key, in place of the placeholder image while there is no data yet: at startup and while the source is gone. Without a title the tile shows the label of its reading.
- **Idle title** – fades the graph and the value to that title after the tile has shown zero for the time under **Idle after** (`5s` to `1 hour`, default `10s`), and back as soon as it shows a value again. What counts is the value on the tile: 1.7 KB/s on a tile in MB/s reads 0 and is idle. Meant for readings that are only alive now and then, such as FPS. A tile with an active threshold alert keeps showing the reading. The fade takes 1.5 seconds and adds no samples to the graph.

The **Scale** section sets the range of the graph:

- **Range** – `Manual` uses the Min/Max fields. `Auto (recent history)` fits the range to the readings that are in the graph at that moment, with some padding. A tile holds 72 readings, about 72 seconds at one reading per second, and a longer **Update every** covers a longer period. `Sensor Min / Max` follows the MIN/MAX that the source has recorded for the selected sensor. Neither automatic mode says anything about safe limits for the hardware. The manual limits are kept when you switch modes, and the points already in the graph are redrawn when the range changes.
- **Reset on press** – with it enabled, pressing the key resets the recorded MIN/MAX of the selected sensor in Libre Hardware Monitor and clears the graph history of the tile. Other sensors are not touched. It is off by default. While an alert is active, a press snoozes or clears the alert as before. The source has to support the reset: Libre Hardware Monitor 0.9.6, or lhm-companion 0.1.16 or newer. With any other source the tile stays as it is and the plugin log gets an error.

The **Composite Dashboard** and **Derived Metric** tiles have the same **Display**, **Timing & Smoothing** and **Scale** sections. A Composite tile has the options of one reading per slot and the options of the key under **Whole Key**.

### Title behavior

- By default the tile shows the reading label returned by Libre Hardware Monitor inside the graph area.  
- Entering text in the **Title** field replaces that label; Stream Deck stores the custom string per action.
- If you enable the **Show Title** checkbox in Stream Deck’s title settings, the text renders outside the graph (the standard Stream Deck caption) while the graph can be left empty.  
- Clearing the Title field while **Show Title** is enabled produces an empty caption, letting you hide the text entirely when you only want the graph.

### Threshold alerts

- Add as many thresholds as you want; each can be enabled/disabled independently.
- Each threshold defines a comparison operator and value (e.g. `>= 70`).
- **Order matters:** thresholds are evaluated **top → bottom**, and the **last match wins**. Use the arrow buttons to move a threshold up/down.
- Per-threshold colors: background, foreground, highlight, value text, and alert text.
- Optional alert text is shown **under** the value; supports `{value}` and `{unit}` placeholders.
- **Hysteresis** – the reading must clear the threshold by this amount before the alert deactivates, preventing rapid on/off flicker.
- **Dwell time** – the threshold must be exceeded for this many milliseconds before the alert activates.
- **Cooldown** – after an alert clears, it cannot trigger again until this many milliseconds have passed (default: 5000 ms).
- **Sticky alerts** – once triggered, the alert stays active until cleared manually by pressing the key.
- **Bring to front** – on a page of a Dial Carousel only. When the threshold triggers, its page becomes the active one on the dial.

Thresholds can also be defined once under **Global Thresholds** in the Settings action, optionally for one **Sensor type** (temperature, fan, usage, and so on). Global thresholds apply to every matching tile automatically and can be suppressed per tile in its **Global Thresholds** section.

#### Threshold snooze

Press the key while an alert is active to step through snooze presets: **5m**, **15m**, **1h**, and **Until resumed**. Snoozed tiles render in a muted state with a countdown. Pressing again cycles to the next preset; pressing past the last preset resumes normal alert behavior.

## Troubleshooting

- **Tiles show "Libre Hardware Monitor Unavailable" or the placeholder image**: the plugin gets no data from the source of the tile. Check that Libre Hardware Monitor is running with its Remote Web Server active, and that the host and port of the source profile in the Settings action open `data.json` in a browser.
- **A source has `(unavailable)` after its name**: the machine of that source profile does not answer. Tiles on other sources keep updating.
- **A tile shows the placeholder, or a dial page "Reading missing", after an upgrade or a hardware change**: the reading the tile was set to is no longer there under its id. Open the tile's configuration and select the sensor and reading again.
- **Reporting a bug**: the plugin writes a log to `%APPDATA%\Elgato\StreamDeck\Plugins\com.moeilijk.lhm.sdPlugin\lhm.log`. On Linux `lhm.log` is in the plugin folder, next to the `lhm` binary. The last lines are usually enough to pinpoint the problem. Please attach them to your issue.

## Building from source

Requires Go. The Windows binaries are pure Go and cross-compile from Linux/WSL. `make plugin-linux` also builds lhm-companion from a checkout of its repository, whose path is in `COMPANION_DIR`. Every build fetches the shared code from [streamdeck-core](https://github.com/moeilijk/streamdeck-core).

```sh
make plugin         # builds lhm.exe and lhm-bridge.exe into the .sdPlugin folder
make plugin-linux   # builds the Linux binaries lhm, lhm-bridge and lhm-companion
make verify         # builds the Windows binaries, runs the Go, Property Inspector and script tests
make release        # packs build/com.moeilijk.lhm-X.Y.Z.streamDeckPlugin
make release-linux  # packs build/com.moeilijk.lhm-linux-X.Y.Z.streamDeckPlugin
```

## Credits

Based on the excellent [hwinfo-streamdeck](https://github.com/moeilijk/hwinfo-streamdeck) plugin, originally created by Shayne Sweeney and maintained by me since 2026. Portions of this implementation and README were drafted with AI assistance and reviewed before release.

## License

[GPL-3.0](LICENSE). As a derivative of the hwinfo-streamdeck plugin, this project carries the same license, applied with the permission of Shayne Sweeney, the original author.

The plugin embeds the font Roboto Condensed Bold, which is licensed under the [Apache License 2.0](https://github.com/moeilijk/streamdeck-core/blob/main/graph/fonts/LICENSE.txt). The license text ships with the plugin in `licenses/RobotoCondensed-LICENSE.txt`.

The plugin also ships the font DejaVu Sans Bold, which is licensed under the Bitstream Vera license. The license text ships with the plugin in `licenses/DejaVuSans-LICENSE.txt`.
