# CLI Specification

## Main Command
- `deepflow` - Status summary (alias for `deepflow status`)
- `deepflow --help` - Help
- `deepflow --version` - Version

## Daemon Control
- `deepflow daemon start` - Start daemon
- `deepflow daemon stop` - Stop daemon
- `deepflow daemon restart` - Restart daemon
- `deepflow daemon status` - Check daemon status
- `deepflow daemon logs` - Show logs (tail -f)
- `deepflow daemon logs --lines 100` - Show last 100 lines
- `deepflow daemon install` - Install LaunchAgent (auto-start)
- `deepflow daemon uninstall` - Remove LaunchAgent

## Site Blocking
- `deepflow block list` - List blocked sites
- `deepflow block list --active` - List only active
- `deepflow block list --all` - List all (including paused)
- `deepflow block add instagram.com` - Add site (always blocked)
- `deepflow block add youtube.com --schedule "weekdays 09:00-18:00"` - Add with schedule
- `deepflow block remove instagram.com` - Remove site
- `deepflow block remove --id abc123` - Remove by ID
- `deepflow block toggle instagram.com` - Toggle Active/Paused
- `deepflow block enable instagram.com` - Enable
- `deepflow block disable instagram.com` - Disable
- `deepflow block bypass instagram.com` - Interactive bypass menu
- `deepflow block bypass instagram.com --password` - Password bypass
- `deepflow block bypass instagram.com --wait` - Wait bypass
- `deepflow block bypass instagram.com --duration 15` - 15 minutes access
- `deepflow block status` - Status of currently active blocks

## Pomodoro Timer
- `deepflow pomodoro` - Status (alias)
- `deepflow pomodoro status` - Active timer status
- `deepflow pomodoro start` - Start 25m work session
- `deepflow pomodoro start "API dev"` - Start with label
- `deepflow pomodoro start --duration 45 "Deep work"` - Custom duration
- `deepflow pomodoro start --break` - Start 5m break
- `deepflow pomodoro start --break --long` - Start 15m long break
- `deepflow pomodoro pause` - Pause
- `deepflow pomodoro resume` - Resume
- `deepflow pomodoro stop` - Stop/Complete
- `deepflow pomodoro cancel` - Cancel
- `deepflow pomodoro history` - Today's history
- `deepflow pomodoro history --week` - This week
- `deepflow pomodoro history --date 2024-01-15` - Specific date

## Statistics
- `deepflow stats` - Today's summary
- `deepflow stats today` - Today
- `deepflow stats week` - This week
- `deepflow stats month` - This month
- `deepflow stats --from 2024-01-01 --to 2024-01-15` - Custom range
- `deepflow stats apps` - App usage stats
- `deepflow stats categories` - Category usage stats

## Settings
- `deepflow config list` - List all settings
- `deepflow config get <key>` - Get value
- `deepflow config set <key> <value>` - Set value
- `deepflow config set-password` - Set bypass password (interactive)
- `deepflow config reset` - Reset to defaults
- `deepflow config export > settings.json` - Export settings
- `deepflow config import settings.json` - Import settings

## Category Management
- `deepflow category list` - List rules
- `deepflow category set "Discord" productive` - Set rule
- `deepflow category set "YouTube" neutral` - Set rule
- `deepflow category reset "Discord"` - Reset to default

## Aliases
- `deepflow status` -> `deepflow`
- `deepflow focus` -> `deepflow pomodoro start`
- `deepflow break` -> `deepflow pomodoro start --break`
- `deepflow pause` -> `deepflow pomodoro pause`
- `deepflow resume` -> `deepflow pomodoro resume`

## Output Examples

### Status
```text
╔══════════════════════════════════════════════════════════════════╗
║                    🌊 DeepFlow v1.0.0                            ║
╚══════════════════════════════════════════════════════════════════╝

  Status:     ✅ Running (PID: 12847)
  Uptime:     3h 24m
  Memory:     32 MB
  Database:   ~/Library/Application Support/DeepFlow/deepflow.db

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

📊 Today's Summary                                    Jan 15, 2024
┌─────────────────────────────────────────────────────────────────┐
│  Productive    4h 12m   ██████████████████░░░░░░  72%          │
│  Distracted    1h 02m   █████░░░░░░░░░░░░░░░░░░░  18%          │
│  Neutral         35m    ██░░░░░░░░░░░░░░░░░░░░░░  10%          │
├─────────────────────────────────────────────────────────────────┤
│  🍅 Pomodoros:  6 completed  (150 minutes focused)             │
│  🚫 Blocks:     23 attempts blocked                            │
└─────────────────────────────────────────────────────────────────┘

🚫 Active Blocks                               Until: 18:00 today
   • instagram.com          (scheduled: weekdays 09:00-18:00)
   • twitter.com            (scheduled: weekdays 09:00-18:00)
   • youtube.com            (always)

🍅 Current Pomodoro
   ┌─────────────────────────────────────────┐
   │  ⏱️  18:42 remaining                    │
   │  📝 "Backend API Development"           │
   │  ████████████░░░░░░░░  62%              │
   │                                         │
   │  Started: 14:23  •  Ends: 14:48         │
   └─────────────────────────────────────────┘
```
