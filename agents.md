# DeepFlow Agent Guide

This file serves as the entry point for AI Agents working on the DeepFlow project.
The project specifications and plans have been split into modular documents for better manageability.

## ⚡ Current Handoff Snapshot

For current implementation status, recent fixes, runtime notes, and operational commands, read:

- **[AGENT_HANDOFF.md](AGENT_HANDOFF.md)**

## 📂 Documentation Structure

### 🏗 Specifications (`docs/specs/`)
Detailed technical specifications for the system.

- **[Architecture & Structure](docs/specs/architecture.md)**
  - Project summary, high-level architecture, tech stack, file structure.
- **[Database Schema](docs/specs/database.md)**
  - SQL schema, GORM models, default settings.
- **[API Specification](docs/specs/api.md)**
  - REST API endpoints for Daemon communication.
- **[CLI Specification](docs/specs/cli.md)**
  - Command-line interface commands, arguments, and output formats.
- **[Core Functions](docs/specs/core_functions.md)**
  - Key implementations: macOS Window Detection, Notifications, Hosts file management.
- **[Deployment](docs/specs/deployment.md)**
  - Installation scripts, LaunchAgent configuration.

### 📅 Execution Plans (`docs/plans/`)
Step-by-step implementation guide.

- **[Sprint Plans](docs/plans/sprints.md)**
  - Breakdown of Sprints 1-5 with tasks and acceptance criteria.

## 🚀 How to Start

To begin working on the project, instruct the agent to follow the **Sprint 1** plan.

**Prompt for Agent:**
> "Review `docs/specs/architecture.md` and `docs/plans/sprints.md`. Then, execute **Sprint 1** tasks. Start by initializing the project structure."

## 📝 Quick Reference

**Project Name:** DeepFlow
**Type:** macOS Productivity CLI & Daemon
**Stack:** Go (Fiber, Cobra, Gorm, SQLite)

**Key Locations:**
- Daemon Port: `9876`
- Database: `~/Library/Application Support/DeepFlow/deepflow.db`
- Logs: `/usr/local/var/log/deepflow/`
