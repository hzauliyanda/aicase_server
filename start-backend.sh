#!/bin/bash

# 测试用例生成系统 - 一键启动脚本

echo "================================"
echo "测试用例生成系统 - 后端启动"
echo "================================"
echo ""

# 1. 配置Go环境
echo "1️⃣  配置Go环境..."
export GO_HOME="/Users/liyanda/Documents/project_code/go"
export GOROOT="$GO_HOME/pkg/mod/golang.org/toolchain@v0.0.1-go1.24.5.darwin-arm64"
export PATH="$GOROOT/bin:$PATH"

if [ -f "$GOROOT/bin/go" ]; then
    echo "✓ Go 1.24.5: $GOROOT"
    "$GOROOT/bin/go" version
else
    echo "⚠️  Go 1.24.5未找到，使用系统Go"
    unset GOROOT
    go version
fi

echo ""

# 2. 进入后端目录
cd "$(dirname "$0")"

# 3. 编译
if [ ! -f "bin/server" ] || [ "cmd/server/main.go" -nt "bin/server" ]; then
    echo "2️⃣  编译项目..."
    go build -o bin/server cmd/server/main.go
    if [ $? -eq 0 ]; then
        echo "✓ 编译成功"
    else
        echo "✗ 编译失败"
        exit 1
    fi
    echo ""
fi

# 4. 检查MySQL
echo "3️⃣ 检查MySQL..."
if command -v mysql &> /dev/null; then
    echo "✓ MySQL已安装"

    # 尝试连接MySQL
    if mysql -u root -p123456 -e "USE testcase_generator;" 2>/dev/null; then
        echo "✓ 数据库连接成功"
    else
        echo "⚠️  数据库连接失败"
        echo ""
        echo "请执行以下命令创建数据库："
        echo "  mysql -u root -p"
        echo "  CREATE DATABASE IF NOT EXISTS testcase_generator CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
        echo "  exit;"
        echo ""
        read -p "数据库已创建？(Y/n) " db_created
        if [ "$db_created" = "y" ] || [ "$db_created" = "Y" ]; then
            echo "✓ 继续..."
        else
            echo "请先创建数据库后再启动"
            exit 1
        fi
    fi
else
    echo "⚠️  MySQL未安装"
    echo "  安装命令: brew install mysql"
    echo ""
    read -p "是否继续启动服务？(Y/n) " continue
    if [ "$continue" != "y" ] && [ "$continue" != "Y" ]; then
        exit 0
    fi
fi

echo ""
echo "4️⃣ 启动后端服务..."
echo "  服务地址: http://localhost:8080"
echo "  健康检查: curl http://localhost:8080/health"
echo ""

./bin/server
