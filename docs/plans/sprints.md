# Sprint Plans

## SPRINT 1: Infrastructure & Core (3-4 days)
**Goal:** Working daemon, database connection, simple API, basic CLI.

**Tasks:**
1. Initialize Go project (`go mod init`).
2. Setup file structure (`cmd/`, `internal/`, `pkg/`).
3. Setup SQLite database & migrations (GORM).
4. Implement Fiber HTTP server (port 9876).
5. Create `/api/status` and `/api/health` endpoints.
6. Implement Settings CRUD.
7. Create basic CLI structure (Cobra).
8. Write `Makefile` (build, run, test).

**Acceptance Criteria:**
- [ ] `make run` starts the daemon.
- [ ] API responds to health checks.
- [ ] SQLite database is created at correct path.
- [ ] RAM usage < 50MB.

**Start Command:**
> "Start SPRINT 1. Initialize the project structure, setup database connection, and create the basic HTTP server."

---

## SPRINT 2: Site Blocker (3-4 days)
**Goal:** Functional site blocking system.

**Tasks:**
1. Implement `/etc/hosts` manipulation logic.
2. Create Blocked Sites CRUD API.
3. Implement scheduling system (Cron).
4. Implement Bypass mechanism (10 min access).
5. Implement CLI commands: `block add`, `block remove`, `block list`.
6. Handle Sudo permissions gracefully.

**Acceptance Criteria:**
- [ ] Added site is unreachable in browser.
- [ ] Removing site restores access.
- [ ] Bypass works for specified duration.
- [ ] CLI commands function correctly.

---

## SPRINT 3: Activity Tracker (2-3 days)
**Goal:** Track active applications and windows.

**Tasks:**
1. Implement AppleScript for active window detection.
2. Create data collector loop (every 30s).
3. Save to `activities` table.
4. Implement categorization logic (Productive/Distracted).
5. Implement Stats API (`/stats`).
6. Implement CLI command: `deepflow stats`.

**Acceptance Criteria:**
- [ ] Active window is detected correctly.
- [ ] Duration is calculated accurately.
- [ ] Statistics reflect actual usage.

---

## SPRINT 4: Pomodoro Timer (2-3 days)
**Goal:** Full Pomodoro technique implementation.

**Tasks:**
1. Implement Timer logic (Goroutines).
2. Create Session CRUD API.
3. Implement macOS Notifications.
4. CLI commands: `pomodoro start`, `pause`, `status`.
5. Session history recording.

**Acceptance Criteria:**
- [ ] Timer runs and finishes.
- [ ] Notifications appear at end of session.
- [ ] Session is saved to database.

---

## SPRINT 5: CLI Polish & Release (2-3 days)
**Goal:** Production-ready CLI tool.

**Tasks:**
1. Complete all CLI commands.
2. Add colored output & spinners.
3. Improve error handling & help messages.
4. Create Install/Uninstall scripts.
5. Create LaunchAgent for auto-start.
6. Write README.

**Acceptance Criteria:**
- [ ] `deepflow` command works smoothly.
- [ ] Daemon starts automatically on restart.
- [ ] Documentation is complete.
