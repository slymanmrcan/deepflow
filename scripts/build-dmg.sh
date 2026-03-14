#!/usr/bin/env bash

set -euo pipefail

if [[ "$(uname)" != "Darwin" ]]; then
  echo "Error: DMG build is supported only on macOS."
  exit 1
fi

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="${1:-$(date +%Y.%m.%d-%H%M)}"
VOL_NAME="DeepFlow"
PKG_NAME="DeepFlow-${VERSION}"
OUT_DIR="${ROOT_DIR}/dist"
DMG_PATH="${OUT_DIR}/${PKG_NAME}.dmg"
TMP_ROOT="$(mktemp -d /tmp/deepflow-dmg.XXXXXX)"
STAGE_DIR="${TMP_ROOT}/stage"
TMP_DMG_PATH="${TMP_ROOT}/${PKG_NAME}.dmg"

cleanup() {
  rm -rf "${TMP_ROOT}"
}
trap cleanup EXIT

command -v hdiutil >/dev/null 2>&1 || {
  echo "Error: hdiutil not found."
  exit 1
}

command -v go >/dev/null 2>&1 || {
  echo "Error: Go is required."
  exit 1
}

command -v npm >/dev/null 2>&1 || {
  echo "Error: npm is required for web build."
  exit 1
}

echo "==> Cleaning old artifacts"
rm -rf "${STAGE_DIR}"
rm -rf "${OUT_DIR}/dmg-stage"
mkdir -p "${STAGE_DIR}" "${OUT_DIR}"

echo "==> Building backend binaries"
(cd "${ROOT_DIR}" && make build)

echo "==> Building web UI"
(cd "${ROOT_DIR}" && make web-build)

echo "==> Preparing DMG content"
mkdir -p "${STAGE_DIR}/bin" "${STAGE_DIR}/scripts" "${STAGE_DIR}/web"
cp "${ROOT_DIR}/bin/deepflow" "${STAGE_DIR}/bin/deepflow"
cp "${ROOT_DIR}/bin/deepflowd" "${STAGE_DIR}/bin/deepflowd"
cp "${ROOT_DIR}/scripts/install.sh" "${STAGE_DIR}/scripts/install.sh"
cp "${ROOT_DIR}/scripts/com.deepflow.daemon.plist" "${STAGE_DIR}/scripts/com.deepflow.daemon.plist"
cp -R "${ROOT_DIR}/web/dist" "${STAGE_DIR}/web/dist"
cp "${ROOT_DIR}/README.md" "${STAGE_DIR}/README.md"
cp "${ROOT_DIR}/QUICKSTART.md" "${STAGE_DIR}/QUICKSTART.md"

cat > "${STAGE_DIR}/Install.command" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "${SCRIPT_DIR}"
chmod +x ./scripts/install.sh
./scripts/install.sh
EOF
chmod +x "${STAGE_DIR}/Install.command"

echo "==> Creating DMG: ${DMG_PATH}"
rm -f "${DMG_PATH}"
hdiutil create -volname "${VOL_NAME}" -srcfolder "${STAGE_DIR}" -ov -format UDZO "${TMP_DMG_PATH}" >/dev/null
mv "${TMP_DMG_PATH}" "${DMG_PATH}"

echo "==> Done"
echo "DMG: ${DMG_PATH}"
