#!/bin/bash

# Go版本配置脚本 - 使用Go 1.24.5

echo "================================"
echo "配置Go 1.24.5环境"
echo "================================"
echo ""

# 1. 检查Go 1.24.5是否存在
GO_1245_PATH="/Users/liyanda/Documents/project_code/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.24.5.darwin-arm64"

if [ ! -d "$GO_1245_PATH" ]; then
    echo "⚠️  警告: Go 1.24.5目录不存在"
    echo "   路径: $GO_1245_PATH"
    echo ""
    echo "请选择以下方案之一："
    echo ""
    echo "方案1: 使用系统Homebrew的Go (推荐)"
    echo "  系统Go版本: $(go version)"
    echo "  系统Go路径: $(which go)"
    echo ""
    echo "方案2: 安装Go 1.24.5到项目目录"
    echo "  运行: cd /Users/liyanda/Documents/project_code/go && go install golang.org/dl/go1.24.5@latest"
    echo ""
    read -p "使用系统Go吗？(Y/n) " use_system_go
    if [ "$use_system_go" != "n" ] && [ "$use_system_go" != "N" ]; then
        echo "✓ 使用系统Go $(go version | awk '{print $3}')"
        echo ""
        echo "设置环境变量..."

        # 写入到 .envrc 或 .zshrc
        RC_FILE="$HOME/.zshrc"
        echo "" >> "$RC_FILE"
        echo "# 测试用例生成系统 - Go配置" >> "$RC_FILE"
        echo "export GOROOT=" >> "$RC_FILE"
        echo "export PATH=\"\$(go env GOROOT)/bin:\$PATH\"" >> "$RC_FILE"
        echo ""
        echo "✓ 已添加到 $RC_FILE"
        echo "  请运行: source $RC_FILE"
        echo ""
        exit 0
    fi
fi

# 如果Go 1.24.5存在，配置它
if [ -d "$GO_1245_PATH" ]; then
    echo "✓ 找到Go 1.24.5: $GO_1245_PATH"
    echo ""
    echo "设置GOROOT..."
    export GOROOT="$GO_1245_PATH"

    echo "验证Go版本..."
    if "$GOROOT/bin/go" version &>/dev/null; then
        echo "✓ Go 1.24.5可用"
        "$GOROOT/bin/go" version
    else
        echo "✗ Go 1.24.5不可用"
        exit 1
    fi
fi

echo ""
echo "================================"
echo "配置完成！"
echo "================================"
echo ""
echo "当前Go版本:"
$GOROOT/bin/go version
echo ""
echo "GOROOT=$GOROOT"
echo ""
echo "启动后端服务..."
echo "  unset GOROOT"
echo "  cd backend"
echo "  ./bin/server"
echo ""
