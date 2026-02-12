#!/bin/bash

# 测试用例生成系统 - 启动脚本

# 清理可能冲突的Go环境变量
unset GOROOT

echo "当前Go版本: $(go version)"
echo "Go路径: $(which go)"
echo ""

# 进入后端目录
cd "$(dirname "$0")"

# 检查是否需要编译
if [ ! -f "bin/server" ] || [ "cmd/server/main.go" -nt "bin/server" ]; then
    echo "编译后端..."
    go build -o bin/server cmd/server/main.go
    if [ $? -eq 0 ]; then
        echo "✓ 编译成功"
    else
        echo "✗ 编译失败"
        exit 1
    fi
fi

echo ""
echo "启动后端服务..."
echo "数据库: 请确保MySQL已启动并创建了testcase_generator数据库"
echo "配置文件: configs/config.yaml"
echo ""

# 启动服务
./bin/server
