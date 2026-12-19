# term-f1

Replay historical Formula 1 sessions in Windows Terminal. Choose a weekend from 2023 onward, follow a driver around a Braille circuit map, and check the timing tower, weather and race control as the session unfolds. Press **Enter** on a driver to see their laps, sectors, pit stops, tires and telemetry.

![The 2025 Italian Grand Prix on lap 30 of 53, with Verstappen selected in the timing tower and on the Monza track map above the race control feed](docs/screenshots/monza.png)

A keyboard-first companion to [Terminal Player](https://github.com/Raskol91/terminal-player), built with Go, Bubble Tea v2 and Lip Gloss v2. Historical replay only. No account or API key required.

## Run on Windows x64

1. Download [term-f1-windows-amd64.zip](https://github.com/Raskol91/term-f1/releases/latest/download/term-f1-windows-amd64.zip) from the [latest release](https://github.com/Raskol91/term-f1/releases/latest).
2. Extract the ZIP. Open the extracted folder in Windows Terminal and run `.\term-f1.exe` in PowerShell.
3. Select **2025 → Italian Grand Prix → Race** to try Monza. Use the arrows and Enter at each step. The first download shows progress as it saves the session.
4. Press **Space** to pause, **→** to advance a lap and **Enter** to inspect the selected driver.

Use Cascadia Code or another font with Braille glyphs. The replay needs at least 88 columns and 24 rows. A window of 120 × 35 fits the full field for most sessions.

## Keys

| Key | Action |
| --- | --- |
| ↑ / ↓ | Move through the picker or tower. Scroll race control, driver detail or help. |
| Enter | Confirm a choice or open the selected driver from the tower. |
| Tab | Switch focus between timing and race control. The active heading is amber. |
| Space | Pause or resume. At the finish, restart the replay. |
| ← / → | Move one lap back or forward in Race and Sprint, or 60 seconds in timed sessions. |
| [ / ] | Step down or up through 1x, 2x, 5x and 10x. |
| r | Refresh the list of weekends or sessions from OpenF1. |
| ? | Show or hide all keys. |
| Esc | Close help, go back one screen or cancel a download. |
| q / Ctrl+C | Quit and restore the terminal. |

## Reading the replay

- **GAP** is the difference to the leader. **INT** is the interval to the car ahead. A dot means the feed has no reading. Practice and qualifying often lack gaps.
- **TYRE** shows the compound and age in laps. Soft is red (S), medium yellow (M), hard white (H), intermediate green (I) and wet blue (W).
- **LAST** shows the last completed lap. Purple marks the fastest time so far across the field. Green marks a driver's personal best. Sector times in driver detail are in seconds.
- **Track** uses a complete lap from the session's own location samples. Team colors identify the cars. Only the selected car has a label. When cars share a character cell, markers move to nearby free cells. If there is no usable lap, the map says so.
- **Race control** shows the latest messages first, with UTC timestamps. The status badge follows reported flags and safety car messages. Timing and car locations are approximate.

## Downloads and offline use

The picker saves weekend and session lists. Press **r** to get new results during the season. The app downloads a session once and reads it from disk on later visits. A driver's telemetry downloads separately the first time you open that driver. Once cached, both the session and that driver's telemetry work offline.

On Windows the cache lives under `%LOCALAPPDATA%\term-f1\cache`. Each session has its own numbered directory. To download a session again, close the app and remove just that directory. The client limits requests to three per second and 30 per minute. Large datasets arrive in time windows. A busy service or a rate limit may slow progress.

## Build from source

Use Go 1.26 or later. Run these commands from the repository root.

```sh
go mod download
go test ./...
go vet ./...
go run ./cmd/term-f1
```

Tests use local fixtures, including excerpts from OpenF1 session 9912. They make no network calls. Once dependencies are available, set `GOPROXY=off` to check offline.

Run `./build.ps1` in PowerShell on Windows, or `pwsh -File ./build.ps1` on another platform. The script cross-compiles for Windows amd64 with CGO disabled. It writes the ZIP and a SHA-256 checksum into `dist/`. The ZIP contains the executable, this README and its screenshot, the MIT license and third-party notices.

## Data and attribution

Session data comes from [OpenF1](https://openf1.org/), an independent project unaffiliated with Formula 1. This unofficial app is intended for personal, educational, research and non-commercial fan use. The [MIT license](LICENSE) applies to the software. Formula 1 names and marks belong to their respective owners.
