#!/bin/bash

# 测试用例生成系统 - 快速部署脚本

echo "================================"
echo "测试用例生成系统 - 后端部署"
echo "================================"
echo ""

# 检查Go版本
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "检测到Go版本: $GO_VERSION"

# 1. 检查MySQL
echo ""
echo "1. 检查MySQL..."
if command -v mysql &> /dev/null; then
    echo "✓ MySQL已安装"
    # 尝试连接
    if mysql -u root -p123456 -e "SELECT 1" &> /dev/null; then
        echo "✓ MySQL连接成功"
    else
        echo "⚠ MySQL连接失败，请检查密码"
        echo "  提示: 请编辑.env文件设置正确的DB_PASSWORD"
    fi
else
    echo "✗ MySQL未安装"
    echo "  安装命令: brew install mysql"
fi

# 2. 检查Ollama
echo ""
echo "2. 检查Ollama..."
if command -v ollama &> /dev/null; then
    echo "✓ Ollama已安装"
    if curl -s http://localhost:11434/api/tags &> /dev/null; then
        echo "✓ Ollama服务运行中"
    else
        echo "⚠ Ollama服务未运行"
        echo "  启动命令: ollama serve"
    fi
else
    echo "✗ Ollama未安装"
    echo "  安装命令: curl -fsSL https://ollama.com/install.sh | sh"
fi

# 3. 创建数据库
echo ""
echo "3. 初始化数据库..."
read -p "是否创建数据库？(y/N) " create_db
if [ "$create_db" = "y" ] || [ "$create_db" = "Y" ]; then
    mysql -u root -p << EOF
CREATE DATABASE IF NOT EXISTS testcase_generator CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
EOF
    echo "✓ 数据库创建成功"
fi

# 4. 安装依赖
echo ""
echo "4. 安装Go依赖..."
go mod tidy
if [ $? -eq 0 ]; then
    echo "✓ 依赖安装成功"
else
    echo "✗ 依赖安装失败"
    exit 1
fi

# 5. 编译
echo ""
echo "5. 编译项目..."
go build -o bin/server cmd/server/main.go
if [ $? -eq 0 ]; then
    echo "✓ 编译成功"
    echo "  可执行文件: bin/server"
else
    echo "✗ 编译失败"
    echo ""
    echo "可能的问题："
    echo "1. Go版本不匹配 - 当前版本: $GO_VERSION"
    echo "   解决方案1: 使用Go 1.21"
    echo "   解决方案2: 运行 go mod tidy && go build -mod=mod"
    exit 1
fi

# 6. 启动服务
echo ""
echo "6. 启动服务..."
read -p "是否立即启动服务？(Y/n) " start_server
if [ "$start_server" != "n" ] && [ "$start_server" != "N" ]; then
    echo "启动服务中..."
    ./bin/server
fi

echo ""
echo "================================"
echo "部署完成！"
echo "================================"
echo ""
echo "手动启动命令："
echo "  开发模式: go run cmd/server/main.go"
echo "  生产模式: ./bin/server"
echo ""
echo "服务地址: http://localhost:8080"
echo "健康检查: curl http://localhost:8080/health"
echo ""
