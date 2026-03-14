#!/usr/bin/env bash

set -euo pipefail

TS="$(date +%Y%m%d-%H%M%S)"
USER_DB="${HOME}/Library/Application Support/DeepFlow/deepflow.db"
WORKSPACE_DB="$(cd "$(dirname "$0")/.." && pwd)/deepflow.db"

backup_and_remove() {
  local db_path="$1"
  if [[ -f "$db_path" ]]; then
    cp "$db_path" "${db_path}.bak-${TS}"
    rm -f "$db_path"
    echo "Reset: $db_path"
    echo "Backup: ${db_path}.bak-${TS}"
  else
    echo "Skip (not found): $db_path"
  fi
}

backup_and_remove "$USER_DB"
backup_and_remove "$WORKSPACE_DB"

echo "Done. Start daemon again to recreate a fresh database."
