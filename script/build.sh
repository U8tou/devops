#!/usr/bin/env bash
set -euo pipefail

# 构建后端，产物输出到 shh/bin/
#
# 用法:
#   ./build.sh                # 默认编译 linux-amd64
#   ./build.sh linux-amd64    # 编译单个目标
#   ./build.sh all            # 编译 linux-amd64 + windows-amd64
#
# 支持目标:
#   linux-amd64, windows-amd64, darwin-amd64, darwin-arm64,
#   linux-arm64, linux-386, windows-386, darwin-386

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SHH="$ROOT/shh"
ADMIN="$SHH/admin"
BIN="$SHH/bin"

TARGET="${1:-linux-amd64}"

usage() {
    cat <<EOF
用法: $(basename "$0") [target]

  未指定 target 时默认编译 linux-amd64

目标:
  all              编译 linux-amd64 与 windows-amd64
  linux-amd64      Linux x86_64
  windows-amd64    Windows x86_64
  darwin-amd64     macOS x86_64
  darwin-arm64     macOS Apple Silicon
  linux-arm64      Linux ARM64
  linux-386        Linux i386
  windows-386      Windows i386
  darwin-386       macOS i386

示例:
  $(basename "$0")
  $(basename "$0") linux-amd64
  $(basename "$0") all
EOF
}

if [[ "$TARGET" == "-h" || "$TARGET" == "--help" ]]; then
    usage
    exit 0
fi

if [[ ! -f "$SHH/go.work" ]]; then
    echo "[错误] 未找到 shh/go.work，请确认仓库结构。" >&2
    exit 1
fi
if [[ ! -f "$ADMIN/cmd/main.go" ]]; then
    echo "[错误] 未找到 shh/admin/cmd/main.go" >&2
    exit 1
fi

mkdir -p "$BIN"

parse_target() {
    local target="$1"
    case "$target" in
        linux-amd64)   GOOS=linux;   GOARCH=amd64 ;;
        windows-amd64) GOOS=windows; GOARCH=amd64 ;;
        darwin-amd64)  GOOS=darwin;  GOARCH=amd64 ;;
        darwin-arm64)  GOOS=darwin;  GOARCH=arm64 ;;
        linux-arm64)   GOOS=linux;   GOARCH=arm64 ;;
        linux-386)     GOOS=linux;   GOARCH=386 ;;
        windows-386)   GOOS=windows; GOARCH=386 ;;
        darwin-386)    GOOS=darwin;  GOARCH=386 ;;
        *)
            echo "[错误] 不支持的目标: $target" >&2
            usage
            exit 1
            ;;
    esac
}

build_backend() {
    local target="$1"
    parse_target "$target"

    local out_name="shh-$target"
    if [[ "$GOOS" == "windows" ]]; then
        out_name="${out_name}.exe"
    fi
    local out_path="$BIN/$out_name"

    echo "GOOS=$GOOS GOARCH=$GOARCH -> $out_path"
    (
        export CGO_ENABLED=0
        export GOOS GOARCH
        cd "$SHH"
        go build -C admin -trimpath -ldflags="-s -w" -o "$out_path" ./cmd
    )
}

echo "=============================================="
echo "构建中 ..."
echo "=============================================="

if [[ "$TARGET" == "all" ]]; then
    build_backend linux-amd64
    build_backend windows-amd64
else
    build_backend "$TARGET"
fi

echo
echo "[完成] 输出目录: $BIN"
if [[ "$TARGET" == "all" ]]; then
    echo "  - Linux:   shh/bin/shh-linux-amd64"
    echo "  - Windows: shh/bin/shh-windows-amd64.exe"
else
    local_name="shh-$TARGET"
    if [[ "$TARGET" == windows-* ]]; then
        local_name="${local_name}.exe"
    fi
    echo "  - 后端: shh/bin/$local_name"
fi
