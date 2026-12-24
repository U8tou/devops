#!/usr/bin/env bash
set -euo pipefail

# 生成 admin 模块 Swagger 文档（输出到 shh/admin/docs/）
#
# 用法:
#   ./swagger.sh            # 执行 swag init
#   ./swagger.sh --install  # 安装 swag 后再生成

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SHH="$ROOT/shh"
ADMIN="$SHH/admin"
DOCS="$ADMIN/docs"

INSTALL_SWAG=0

usage() {
    cat <<EOF
用法: $(basename "$0") [--install]

  在 shh/admin 下执行 swag init，生成 docs/docs.go、docs/swagger.json、docs/swagger.yaml

选项:
  --install    未找到 swag 时自动执行 go install
  -h, --help   显示帮助

依赖:
  go install github.com/swaggo/swag/cmd/swag@latest
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --install)
            INSTALL_SWAG=1
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "[错误] 未知参数: $1" >&2
            usage
            exit 1
            ;;
    esac
done

if [[ ! -f "$SHH/go.work" ]]; then
    echo "[错误] 未找到 shh/go.work，请确认仓库结构。" >&2
    exit 1
fi
if [[ ! -f "$ADMIN/cmd/main.go" ]]; then
    echo "[错误] 未找到 shh/admin/cmd/main.go" >&2
    exit 1
fi

find_swag() {
    if command -v swag >/dev/null 2>&1; then
        command -v swag
        return 0
    fi

    local gopath bin
    gopath="$(go env GOPATH)"
    bin="$gopath/bin/swag"
    if [[ -x "$bin" ]]; then
        echo "$bin"
        return 0
    fi

    if [[ "$INSTALL_SWAG" -eq 1 ]]; then
        echo "[提示] 正在安装 swag ..."
        go install github.com/swaggo/swag/cmd/swag@latest
        if command -v swag >/dev/null 2>&1; then
            command -v swag
            return 0
        fi
        if [[ -x "$bin" ]]; then
            echo "$bin"
            return 0
        fi
    fi

    echo "[错误] 未找到 swag，请执行: go install github.com/swaggo/swag/cmd/swag@latest" >&2
    echo "       或使用: $(basename "$0") --install" >&2
    return 1
}

SWAG="$(find_swag)"

echo "=============================================="
echo "生成 Swagger 文档 ..."
echo "=============================================="
echo "目录: $ADMIN"
echo "命令: swag init -g cmd/main.go -o docs -d .,../pkg/resp,../system/model --parseInternal"
echo

(
    cd "$ADMIN"
    "$SWAG" init \
        -g cmd/main.go \
        -o docs \
        -d ".,../pkg/resp,../system/model" \
        --parseInternal
)

echo
echo "[完成] 文档已生成:"
echo "  - $DOCS/docs.go"
echo "  - $DOCS/swagger.json"
echo "  - $DOCS/swagger.yaml"
