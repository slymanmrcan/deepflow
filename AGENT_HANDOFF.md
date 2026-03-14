# DeepFlow Agent Handoff

Last updated: 2026-02-25

## Purpose
This document is a practical handoff for agents so work can continue from the current project state without restarting analysis from zero.

## Current Product State
- DeepFlow is running as a local macOS daemon + web UI + CLI tool.
- Core features working:
  - Activity tracking (app + title)
  - Site blocker (hosts based; root required)
  - Pomodoro timer
  - Stats API + dashboard
- Activity timeline now uses server-side pagination and filtering.
- Overview supports daily/weekly summary and title-based aggregation.
- Settings UI exists for:
  - tracker interval (seconds)
  - retention days (data lifetime)
  - purge old activity data
  - SQLite VACUUM trigger
  - reset activity data
  - URL capture status visibility

## Important Runtime Notes
- Daemon port: `9876`
- Primary DB path: `~/Library/Application Support/DeepFlow/deepflow.db`
- Root is still needed for blocker (`/etc/hosts` updates).
- Tracker can run without root, but blocker cannot.
- URL capture may fail if macOS permissions are missing.
- SQLite runs with WAL mode enabled.

## Key Backend Changes Already Implemented
- Stats API:
  - `/api/stats` supports `period=day|week`
  - returns `title_usage` for title-based totals
- Activity API:
  - `/api/stats/activities` supports:
    - `page`, `page_size`
    - `q`, `category`, `sort`
- Settings API:
  - `GET /api/settings`
  - `PUT /api/settings`
  - `POST /api/settings/reset-activities?confirm=yes`
  - `POST /api/settings/purge-activities?confirm=yes&days=<n>`
  - `POST /api/settings/vacuum?confirm=yes`
- Tracker:
  - configurable interval at runtime
  - AFK check
  - merge-window logic to reduce noisy rows

## URL / Title Normalization Status
- Implemented normalization for title summaries:
  - X/Twitter -> `X (Twitter)`
  - YouTube -> `YouTube`
  - ChatGPT -> `ChatGPT`
- Tracker enrichment attempts to detect URL from active browser tab.
- URL diagnostics are now exposed:
  - `url_capture_status`
  - `url_capture_reason`
- If URL is still missing, classification may rely only on title patterns.

## Common Operator Commands
- Build:
  - `make build`
- Run daemon manually:
  - `sudo ./bin/deepflowd`
- Restart daemon:
  - `sudo pkill -f deepflowd || true`
  - `sudo ./bin/deepflowd`
- Run tests:
  - `go test ./...`
- Web lint:
  - `cd web && npm run lint`
- Reset DB with backup:
  - `./scripts/reset-db.sh`
- Purge old activities via API example:
  - `curl -X POST "http://localhost:9876/api/settings/purge-activities?confirm=yes&days=90"`
- VACUUM via API example:
  - `curl -X POST "http://localhost:9876/api/settings/vacuum?confirm=yes"`

## macOS Permissions Checklist (for URL capture)
- Privacy & Security > Accessibility:
  - allow the terminal app used to run daemon
  - allow `deepflowd` if visible
- Privacy & Security > Automation:
  - allow control for `System Events`
  - allow browser automation (`Brave Browser`, `Google Chrome`, `Safari`, `Arc` if used)
- After permission changes, restart daemon.

## Known Gaps / Risks
- URL capture still environment-dependent; if permissions are denied, URL stays empty.
- Existing historical rows are not fully reprocessed unless reset/migration is run.
- Blocker still depends on root process model.

## Recommended Next Steps
- Add explicit migration command for retroactive category/title normalization on old rows.
- Improve URL capture diagnostics (show exact failure reason in settings/debug).
- Add retention policy options (30/90/180-day cleanup) in settings UI.
