# API Specification

Base URL: `http://localhost:9876/api/v1`

## System
- `GET /status` - Daemon status
- `GET /health` - Health check (uptime, memory)

## Blocker
- `GET /blocker/sites` - List all sites
- `POST /blocker/sites` - Add site
  - Body: `{"domain": "instagram.com", "schedule_type": "always"}`
- `GET /blocker/sites/:id` - Get site details
- `PUT /blocker/sites/:id` - Update site
- `DELETE /blocker/sites/:id` - Delete site
- `PUT /blocker/sites/:id/toggle` - Toggle Active/Inactive
- `POST /blocker/bypass` - Request bypass
  - Body: `{"domain": "instagram.com", "method": "password", "password": "xxx"}`
  - Body: `{"domain": "instagram.com", "method": "wait"}`
- `GET /blocker/bypass/:domain/status` - Bypass status (wait time, etc.)
- `GET /blocker/status` - General blocker status (active blocks)

## Activity Tracker
- `GET /activities` - List activities (query: `?date=2024-01-15&category=productive`)
- `GET /activities/current` - Current active window
- `GET /activities/summary` - Today's summary
- `PUT /activities/categorize` - Manually categorize app
  - Body: `{"app_name": "Discord", "category": "productive"}`

## Pomodoro
- `GET /pomodoro/current` - Current session
- `POST /pomodoro/start` - Start session
  - Body: `{"duration": 25, "label": "API Development", "type": "work"}`
- `POST /pomodoro/pause` - Pause session
- `POST /pomodoro/resume` - Resume session
- `POST /pomodoro/complete` - Complete session (early finish)
- `POST /pomodoro/cancel` - Cancel session
- `GET /pomodoro/history` - Session history (query: `?date=2024-01-15`)

## Stats
- `GET /stats/today` - Today's summary
- `GET /stats/week` - Weekly summary
- `GET /stats/month` - Monthly summary
- `GET /stats/range` - Custom range (`?from=2024-01-01&to=2024-01-15`)
- `GET /stats/apps` - App-based stats
- `GET /stats/categories` - Category-based stats

## Settings
- `GET /settings` - Get all settings
- `GET /settings/:key` - Get single setting
- `PUT /settings/:key` - Update setting
  - Body: `{"value": "30"}`
- `POST /settings/bypass-password` - Set bypass password
  - Body: `{"password": "newpassword123"}`
