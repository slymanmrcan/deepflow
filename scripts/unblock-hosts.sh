#!/usr/bin/env bash

set -euo pipefail

if [[ "$(uname)" != "Darwin" ]]; then
  echo "Error: This script is for macOS."
  exit 1
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "Error: Run with sudo."
  echo "Usage: sudo ./scripts/unblock-hosts.sh"
  exit 1
fi

HOSTS_FILE="/etc/hosts"
TMP_FILE="$(mktemp /tmp/deepflow-hosts.XXXXXX)"

awk '
  /# >>> DEEPFLOW BLOCK START <<</ {in_block=1; next}
  /# >>> DEEPFLOW BLOCK END <<</ {in_block=0; next}
  in_block == 0 {print}
' "${HOSTS_FILE}" > "${TMP_FILE}"

cat "${TMP_FILE}" > "${HOSTS_FILE}"
chmod 644 "${HOSTS_FILE}"
rm -f "${TMP_FILE}"

dscacheutil -flushcache >/dev/null 2>&1 || true
killall -HUP mDNSResponder >/dev/null 2>&1 || true

echo "DeepFlow hosts entries removed from /etc/hosts."
