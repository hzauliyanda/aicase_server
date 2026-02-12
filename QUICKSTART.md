# 快速启动指南

## 前置条件检查

### 1. 检查Go环境
```bash
go version
# 应该显示: go version go1.21.x ...
```

### 2. 检查MySQL
```bash
# macOS
mysql --version

# 启动MySQL (如果未启动)
brew services start mysql

# Linux
systemctl status mysql
sudo systemctl start mysql
```

### 3. 创建数据库
```bash
mysql -u root -p
```
```sql
CREATE DATABASE IF NOT EXISTS testcase_generator CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
exit;
```

### 4. 配置数据库密码
编辑 `configs/config.yaml`，修改密码：
```yaml
database:
  password: your_actual_password  # 改为你的MySQL密码
```

或者使用环境变量：
```bash
export DB_PASSWORD=your_actual_password
```

## 启动步骤

### 方式1：使用启动脚本（推荐）
```bash
cd backend
./start.sh
```

### 方式2：直接运行
```bash
cd backend
go run cmd/server/main.go
```

### 方式3：编译后运行
```bash
cd backend
go build -o bin/server cmd/server/main.go
./bin/server
```

## 验证服务

### 1. 检查服务状态
```bash
curl http://localhost:8080/health
```
应该返回：
```json
{"status":"ok"}
```

### 2. 测试创建需求
```bash
curl -X POST http://localhost:8080/api/v1/requirements \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试需求",
    "content": "这是一个测试需求文档。"
  }'
```

## 使用本地AI模型

### 安装Ollama
```bash
curl -fsSL https://ollama.com/install.sh | sh
```

### 启动Ollama服务
```bash
ollama serve
```

### 拉取模型
```bash
ollama pull gpt-oss:120b
```

### 验证Ollama
```bash
curl http://localhost:11434/api/tags
```

## 常见问题

### Q: 数据库连接失败
A: 检查MySQL是否启动，密码是否正确

### Q: AI请求超时
A:
1. 确保Ollama服务运行中: `ps aux | grep ollama`
2. 检查模型是否下载: `ollama list`
3. 模型首次运行会下载，请耐心等待

### Q: 端口被占用
A: 修改 `configs/config.yaml` 中的端口号

## 测试完整流程

1. 启动后端: `./start.sh`
2. 启动前端: `cd ../frontend && npm run dev`
3. 访问: http://localhost:3000
4. 创建需求
5. 点击"生成测试用例"
6. 观察控制台输出和前端进度

## 后台运行

### 使用nohup
```bash
nohup ./start.sh > server.log 2>&1 &
```

### 查看日志
```bash
tail -f server.log
```

### 停止服务
```bash
ps aux | grep "server/main"
kill <PID>
```
