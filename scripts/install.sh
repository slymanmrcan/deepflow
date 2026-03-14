#!/usr/bin/env bash

set -euo pipefail

if [[ "$(uname)" != "Darwin" ]]; then
  echo "Error: DeepFlow installer supports macOS only."
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  if [[ ! -x "./bin/deepflow" || ! -x "./bin/deepflowd" ]]; then
    echo "Error: Go is required to build DeepFlow."
    exit 1
  fi
fi

if [[ -x "./bin/deepflow" && -x "./bin/deepflowd" ]]; then
  echo "Using prebuilt binaries from ./bin"
else
  echo "Building..."
  make build
fi

echo "Installing binaries..."
sudo install -m 0755 ./bin/deepflow /usr/local/bin/deepflow
sudo install -m 0755 ./bin/deepflowd /usr/local/bin/deepflowd

echo "Installing LaunchDaemon..."
sudo cp ./scripts/com.deepflow.daemon.plist /Library/LaunchDaemons/com.deepflow.daemon.plist
sudo chown root:wheel /Library/LaunchDaemons/com.deepflow.daemon.plist
sudo launchctl load -w /Library/LaunchDaemons/com.deepflow.daemon.plist

echo "Done."
