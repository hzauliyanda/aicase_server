# 测试用例生成系统 - 后端

基于 Golang + Gin + GORM + MySQL 的测试用例生成系统后端服务。

## 技术栈

- **Go 1.21+** - 编程语言
- **Gin** - Web框架
- **GORM** - ORM框架
- **MySQL 8.0+** - 数据库
- **Ollama** - 本地AI模型部署工具

## 功能特性

- ✅ 需求管理（CRUD）
- ✅ **分段生成测试点** - 将长需求文档分段处理，避免超出AI上下文限制
- ✅ **智能整合测试点** - AI自动合并重复和相似的测试点
- ✅ 测试用例生成
- ✅ 异步任务处理
- ✅ 任务进度追踪

## 分段生成测试点流程

```
需求文档 (9000字)
    ↓
自动分段 (每段3000字)
    ↓
┌─────────┬─────────┬─────────┐
│  第1段  │  第2段  │  第3段  │
└────┬────┴────┬────┴────┬────┘
     │         │         │
     ▼         ▼         ▼
  AI生成    AI生成    AI生成
     │         │         │
     └─────────┴─────────┘
              ▼
        AI智能整合
     (去重、合并、排序)
              ▼
        完整测试点列表
```

## 快速开始

### 1. 环境准备

#### 安装Go
```bash
# macOS
brew install go

# Linux
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

#### 安装MySQL
```bash
# macOS
brew install mysql
brew services start mysql

# Linux (Ubuntu)
sudo apt update
sudo apt install mysql-server
sudo systemctl start mysql
```

#### 安装Ollama (本地AI模型)
```bash
# macOS/Linux
curl -fsSL https://ollama.com/install.sh | sh

# 启动Ollama服务
ollama serve

# 拉取模型
ollama pull gpt-oss:120b
```

### 2. 数据库初始化

```bash
# 创建数据库
mysql -u root -p
```

```sql
CREATE DATABASE testcase_generator CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
exit;
```

### 3. 配置

编辑 `configs/config.yaml`:

```yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 3306
  username: root
  password: your_password  # 修改为你的密码
  database: testcase_generator

ai:
  provider: ollama
  base_url: http://localhost:11434
  model: gpt-oss:120b  # 或其他模型
  timeout: 300s
  max_retries: 3
```

### 4. 安装依赖

```bash
cd backend
go mod download
```

### 5. 运行

```bash
go run cmd/server/main.go
```

服务将启动在 http://localhost:8080

## API文档

### 需求管理

#### 创建需求
```http
POST /api/v1/requirements
Content-Type: application/json

{
  "title": "用户登录功能需求",
  "content": "需求文档内容..."
}
```

#### 获取需求列表
```http
GET /api/v1/requirements?page=1&page_size=20
```

#### 获取需求详情
```http
GET /api/v1/requirements/:id
```

### 生成测试用例

```http
POST /api/v1/requirements/:id/generate
Content-Type: application/json

{
  "ai_model": "gpt-oss:120b",
  "generate_points": true,
  "generate_cases": true,
  "max_cases_per_point": 5,
  "chunk_size": 3000
}
```

参数说明：
- `ai_model`: AI模型名称
- `generate_points`: 是否生成测试点
- `generate_cases`: 是否生成测试用例
- `max_cases_per_point`: 每个测试点生成多少个用例
- `chunk_size`: 需求文档分段大小（字符数），默认3000

响应：
```json
{
  "code": 0,
  "data": {
    "task_id": "task_1234567890",
    "status": "pending",
    "estimated_time": 300
  }
}
```

### 查询任务状态

```http
GET /api/v1/tasks/:taskId
```

响应：
```json
{
  "code": 0,
  "data": {
    "id": "task_1234567890",
    "status": "running",
    "progress": {
      "total": 25,
      "processed": 10,
      "percentage": 40
    }
  }
}
```

## 分段生成策略

### 自动分段规则

1. **按段落分割**: 使用 `\n\n` 作为分隔符
2. **大小限制**: 每段不超过 `chunk_size` 字符
3. **内容完整性**: 确保段落不会被截断

### 整合策略

AI会自动：
- 去除重复的测试点
- 合并相似的测试点
- 按逻辑顺序排列
- 确保覆盖面完整

## 配置说明

### AI模型配置

#### Ollama本地模型
```yaml
ai:
  provider: ollama
  base_url: http://localhost:11434
  model: gpt-oss:120b
  timeout: 300s
```

#### 其他模型

```yaml
# DeepSeek
ai:
  provider: ollama
  model: deepseek-coder:33b

# Llama 3
ai:
  provider: ollama
  model: llama3:70b

# Qwen
ai:
  provider: ollama
  model: qwen:72b
```

### 分段大小配置

根据模型的上下文窗口大小调整：

| 模型 | 上下文窗口 | 推荐chunk_size |
|------|-----------|----------------|
| gpt-oss:120b | 128K | 3000-5000 |
| deepseek-coder:33b | 32K | 2000-3000 |
| llama3:70b | 8K | 1500-2000 |

## 开发说明

### 项目结构

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # 程序入口
├── internal/
│   ├── ai/                      # AI客户端
│   │   ├── client.go
│   │   └── prompts.go
│   ├── api/handler/             # HTTP处理器
│   ├── config/                  # 配置
│   ├── model/                   # 数据模型
│   ├── pkg/                     # 工具包
│   │   ├── database/
│   │   └── response/
│   ├── repository/              # 数据访问层
│   └── service/                 # 业务逻辑层
├── configs/
│   └── config.yaml              # 配置文件
├── migrations/
│   └── 001_init.sql             # 数据库初始化
├── go.mod
└── go.sum
```

### 构建生产版本

```bash
go build -o bin/server cmd/server/main.go
```

### 运行生产版本

```bash
./bin/server
```

## 故障排查

### 1. 数据库连接失败
```
错误: 连接数据库失败: dial tcp 127.0.0.1:3306: connect: connection refused
解决: 检查MySQL是否启动
```

### 2. AI请求超时
```
错误: 请求失败，已重试3次: context deadline exceeded
解决:
1. 检查Ollama是否运行: ps aux | grep ollama
2. 检查模型是否下载: ollama list
3. 增加timeout配置
```

### 3. AI响应解析失败
```
错误: 解析AI响应失败: invalid character
解决: 检查AI模型是否支持JSON输出，尝试更换模型
```

## 性能优化

### 1. 并发处理
```go
// 可以在generation_service.go中并发处理各段
var wg sync.WaitGroup
semaphore := make(chan struct{}, 3) // 限制并发数

for _, chunk := range chunks {
    wg.Add(1)
    go func(chunk string) {
        defer wg.Done()
        semaphore <- struct{}{}
        defer func() { <-semaphore }()

        // 处理chunk
    }(chunk)
}
wg.Wait()
```

### 2. 数据库批量操作
```go
// 已实现批量插入
repo.BatchCreate(ctx, testCases)
```

## 许可证

MIT
