#!/usr/bin/env bash
set -euo pipefail

# 用法:
#   ./deploy/sync-downloads.sh <release_tag> <server_origin> [target_dir]
# 示例:
#   ./deploy/sync-downloads.sh v1.0.0 http://你的服务器地址 /var/www/maja/downloads

if [ "$#" -lt 2 ]; then
  echo "Usage: $0 <release_tag> <server_origin> [target_dir]" >&2
  echo "Example: $0 v1.0.0 http://example.com /var/www/maja/downloads" >&2
  exit 1
fi

TAG="$1"
SERVER_ORIGIN="${2%/}"
TARGET_DIR="${3:-/var/www/maja/downloads}"
REPO="${GITHUB_REPO:-chaochaoxia/maja}"
RELEASE_BASE="https://github.com/${REPO}/releases/download/${TAG}"

mkdir -p "$TARGET_DIR"

ASSETS=(
  "Maja-Android-arm64.apk"
  "Maja-Windows-x64.exe"
  "Maja-Windows-x64.exe.sig"
  "Maja-macOS-arm64.dmg"
  "Maja-macOS-arm64.app.tar.gz"
  "Maja-macOS-arm64.app.tar.gz.sig"
)

for FILE in "${ASSETS[@]}"; do
  echo "==> Downloading ${FILE} (${TAG})..."
  if ! curl -fsSL "${RELEASE_BASE}/${FILE}" -o "${TARGET_DIR}/${FILE}.tmp"; then
    echo "    Skipped ${FILE} (not present in release ${TAG})"
    rm -f "${TARGET_DIR}/${FILE}.tmp"
    continue
  fi
  mv "${TARGET_DIR}/${FILE}.tmp" "${TARGET_DIR}/${FILE}"
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
node "${SCRIPT_DIR}/scripts/generate-latest-json.mjs" \
  --dir "$TARGET_DIR" \
  --tag "$TAG" \
  --base-url "${SERVER_ORIGIN}/downloads"

echo "==> Sync complete! Contents of ${TARGET_DIR}:"
ls -lh "$TARGET_DIR"
