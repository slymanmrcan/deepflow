# Deployment Specifications

## LaunchDaemon (Auto-start, Root)
File: `scripts/com.deepflow.daemon.plist`

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
  <dict>
    <key>Label</key>
    <string>com.deepflow.daemon</string>

    <key>ProgramArguments</key>
    <array>
      <string>/usr/local/bin/deepflowd</string>
    </array>

    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>

    <key>StandardOutPath</key>
    <string>/tmp/deepflowd.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/deepflowd.log</string>
  </dict>
</plist>
```

## Install Script (macOS)
File: `scripts/install.sh`

```bash
#!/usr/bin/env bash

set -euo pipefail

if [[ "$(uname)" != "Darwin" ]]; then
  echo "Error: DeepFlow installer supports macOS only."
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go is required to build DeepFlow."
  exit 1
fi

echo "Building..."
make build

echo "Installing binaries..."
sudo install -m 0755 ./bin/deepflow /usr/local/bin/deepflow
sudo install -m 0755 ./bin/deepflowd /usr/local/bin/deepflowd

echo "Installing LaunchDaemon..."
sudo cp ./scripts/com.deepflow.daemon.plist /Library/LaunchDaemons/com.deepflow.daemon.plist
sudo chown root:wheel /Library/LaunchDaemons/com.deepflow.daemon.plist
sudo launchctl load -w /Library/LaunchDaemons/com.deepflow.daemon.plist

echo "Done."
```
