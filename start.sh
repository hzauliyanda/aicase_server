#!/bin/bash

# 测试用例生成系统 - 一键启动脚本

echo "================================"
echo "测试用例生成系统 - 后端启动"
echo "================================"
echo ""

# 清理可能冲突的环境变量
unset GOROOT

echo "1️⃣ 当前Go版本:"
go version
echo ""

# 进入后端目录
cd "$(dirname "$0")"

# 2. 编译
if [ ! -f "bin/server" ] || [ "cmd/server/main.go" -nt "bin/server" ]; then
    echo "2️⃣ 编译项目..."
    go build -o bin/server cmd/server/main.go
    if [ $? -eq 0 ]; then
        echo "✅ 编译成功！"
    else
        echo "❌ 编译失败"
        exit 1
    fi
    echo ""
fi

# 3. 检查数据库配置
echo "3️⃣ 数据库配置:"
echo "   数据库名: testcase_generator"
echo "   配置文件: configs/config.yaml"
echo ""

# 读取密码
if [ -f ".env" ]; then
    source .env
fi

if [ -z "$DB_PASSWORD" ]; then
    DB_PASSWORD="your_password"
fi

# 更新配置文件中的密码
sed "s/password: .*/password: $DB_PASSWORD/" configs/config.yaml > /dev/null 2>&1

echo "   用户名: root"
echo "   密码: $DB_PASSWORD"
echo ""

# 4. 尝试连接数据库
echo "4️⃣ 测试数据库连接..."
if mysql -u root -p"$DB_PASSWORD" -e "SELECT 1;" &>/dev/null; then
    echo "✅ MySQL连接成功"

    # 创建数据库
    echo ""
    echo "   创建数据库 testcase_generator..."
    mysql -u root -p"$DB_PASSWORD" <<EOF 2>/dev/null
CREATE DATABASE IF NOT EXISTS testcase_generator CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
EOF
    if [ $? -eq 0 ]; then
        echo "✅ 数据库准备就绪"
    else
        echo "⚠️  数据库可能已存在，继续..."
    fi
else
    echo "❌ MySQL连接失败"
    echo ""
    echo "请检查："
    echo "  1. MySQL是否已启动"
    echo "  2. MySQL密码是否正确"
    echo ""
    echo "启动MySQL:"
    echo "  macOS: brew services start mysql"
    echo "  或: sudo /usr/local/mysql/support-files/mysql.server start"
    echo ""
    read -p "是否继续启动服务（数据库未连接）？(y/N) " continue_start
    if [ "$continue_start" != "y" ] && [ "$continue_start" != "Y" ]; then
        echo "已取消"
        exit 1
    fi
fi

echo ""
echo "5️⃣ 启动后端服务..."
echo "   服务地址: http://localhost:8080"
echo "   API文档: http://localhost:8080/health"
echo ""
echo "按 Ctrl+C 停止服务"
echo ""

./bin/server
