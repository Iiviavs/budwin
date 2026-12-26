<div align="center">
  <img src="frontend/public/logo.png" width="96" height="96" alt="budwin" />
  <h1>budwin</h1>
  <p>A Windows tray companion for hardware monitoring, conservative cleanup, and reversible game profiles.</p>
</div>

## What works

- Live CPU, RAM, network and disk telemetry, with rolling charts.
- NVIDIA GPU telemetry through `nvidia-smi`, when available.
- A process list with memory usage and protected-system-process checks.
- Startup registry controls, tray companion, and a floating HUD.
- Cleanup of unused regular files older than seven days in the current user's `LocalAppData/Temp` and `LocalAppData/CrashDumps` folders.

Cleanup skips locked files, reparse points (including junctions), hard links, read-only/system files and virtual disks. It counts bytes only for successful file deletions. It does not delete game installers, launcher downloads, browser/shader caches, Windows Update data, or Recycle Bin contents. Folder names alone do not establish that files are disposable duplicates.

## Game Boost

Game Boost temporarily selects the existing High Performance plan and requests a 1 ms timer. When a supported game is detected, it also saves and raises that game's process priority. Availability depends on Windows permissions and the installed power plans; failures are reported rather than treated as success. These settings are not proof of an FPS or latency improvement.

Before changing settings, Budwin writes a recovery journal to `%APPDATA%/budwin/boost-session.json`. Disabling Game Boost or quitting Budwin restores the original power-plan GUID, the app's prior timer-request state, and the same game process's original priority. Process creation time prevents restoring priority to a reused PID. After an interrupted session, the next launch attempts to restore the saved power plan and surviving game priority. Timer requests from the old process have already ended.

Failed restores retain recovery data and can be retried from the Optimizer. Budwin permits one running instance to avoid competing sessions. Closing its window keeps it running in the tray; quitting performs restoration.

Auto-Boost is opt-in for each app session. Game Boost does not change mouse acceleration, DVR registry settings, CPU parking values, or other processes' working sets.

## Honest status reporting

Audio scheduling reads the Windows MMCSS Audio task preference and can request the documented `High` scheduling category, with errors and read-back verification. Buffer latency and exclusive-mode use remain unmeasured.

The old permanent FPS tweak bundle, quiet/fan profile, display dimming, game duplicate deletion, and memory trimming are disabled until they have trustworthy implementations. They must not report invented performance, cooling, or cleanup results. The session monitor records resource telemetry; it does not measure FPS, end-to-end input latency, or frame-time stability.

This update cannot infer or undo permanent registry/power-plan edits made by older Budwin versions before a recovery journal existed.

## Download

Download `budwin.exe` from [Releases](https://github.com/Iiviavs/budwin/releases). Existing releases may predate these source changes.

## Build from source

Requirements: Windows 10/11, Go 1.25+, and Node.js 22.12+.

```powershell
cd frontend
npm ci
npm run build
cd ..
go test ./...
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o build/bin/budwin.exe .
```

The cleanup regression tests operate in disposable directories. Game Boost tests use a fake Windows backend and never change the host's power plan or game priorities.

## License

MIT © [Iiviavs](https://github.com/Iiviavs)
