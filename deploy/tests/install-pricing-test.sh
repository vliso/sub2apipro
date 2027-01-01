#!/bin/bash
set -euo pipefail

# 安装脚本要求 Bash 4+，macOS 系统自带 Bash 3.2 时跳过执行，避免把环境限制误报成安装器失败。
if (( BASH_VERSINFO[0] < 4 )); then
    echo "install pricing archive checks skipped: Bash 4+ is required"
    exit 0
fi

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
WORK_DIR=$(mktemp -d)
trap 'rm -rf "$WORK_DIR"' EXIT

# 用 POSIX sed 删除安装脚本末行，避免 macOS 不支持 head -n -1。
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
        source /dev/stdin <<< "$(sed '$d' "$ROOT_DIR/deploy/install.sh")"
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
