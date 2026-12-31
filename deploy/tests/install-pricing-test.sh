#!/bin/bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
WORK_DIR=$(mktemp -d)
trap 'rm -rf "$WORK_DIR"' EXIT
price_file=model_prices_and_context_window.json
archive=sub2apipro_0.2.34_linux_amd64.tar.gz

# Exercise the real installer, replacing only the release asset download.
curl() {
    [[ $1 == -sL && $3 == -o ]] || return 1
    cp "$WORK_DIR/${2##*/}" "$4"
}

for layout in resources/model-pricing backend/resources/model-pricing; do
    stage=$(mktemp -d "$WORK_DIR/stage.XXXXXX")
    mkdir -p "$stage/$layout"
    printf '%s\n' "$layout" > "$stage/sub2apipro"
    printf '{"layout":"%s"}\n' "$layout" > "$stage/$layout/$price_file"
    tar -czf "$WORK_DIR/$archive" -C "$stage" .
    (cd "$WORK_DIR" && sha256sum "$archive" > checksums.txt)

    (
        source <(head -n -1 "$ROOT_DIR/deploy/install.sh")
        INSTALL_DIR="$WORK_DIR/install"
        LATEST_VERSION=v0.2.34
        OS=linux
        ARCH=amd64
        download_and_extract
    )
    # Reusing the installation also verifies the second package replaces old prices.
    cmp "$stage/sub2apipro" "$WORK_DIR/install/sub2api"
    cmp "$stage/$layout/$price_file" "$WORK_DIR/install/resources/model-pricing/$price_file"
done
echo "install pricing archive checks passed"
