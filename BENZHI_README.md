# File Renamer - 轻量级文件批量重命名工具

## 项目简介

File Renamer 是一个基于纯 Go 标准库实现的轻量级文件批量重命名服务，提供 RESTful API 接口，支持正则匹配、预览模式、批量操作日志等功能。

## 技术特性

- **纯 Go 实现**: 仅使用 Go 标准库，无任何第三方依赖
- **RESTful API**: 完整的 API 接口设计，遵循 REST 规范
- **正则匹配**: 支持正则表达式进行文件名匹配和替换
- **预览模式**: 可预览重命名操作而不实际执行
- **操作日志**: 所有文件操作都有详细日志记录
- **优雅关闭**: 支持 SIGINT/SIGTERM 信号优雅关闭
- **健康检查**: 提供 /health 和 /ready 端点
- **结构化日志**: JSON 格式日志输出

## 项目结构

```
file-renamer/
├── cmd/
│   └── server/
│       └── main.go              # 程序入口
├── internal/
│   ├── config/
│   │   └── config.go            # 配置管理
│   ├── handler/
│   │   ├── file_handler.go      # 文件操作 HTTP 处理器
│   │   ├── log_handler.go       # 日志 HTTP 处理器
│   │   └── health_handler.go    # 健康检查处理器
│   ├── model/
│   │   ├── rename_task.go       # 重命名任务模型
│   │   └── operation_log.go     # 操作日志模型
│   ├── service/
│   │   └── rename_service.go    # 重命名业务逻辑
│   └── store/
│       └── memory_store.go      # 内存存储层
├── pkg/
│   ├── logger/
│   │   └── logger.go            # 结构化日志
│   └── response/
│       └── response.go          # 统一响应格式
├── go.mod
├── benzhi.Dockerfile
├── build_benzhi_docker.sh
└── BENZHI_README.md
```

## 目录说明

| 目录/文件 | 说明 |
|-----------|------|
| `cmd/server/main.go` | 应用程序入口，负责启动 HTTP 服务器、注册路由、处理信号 |
| `internal/config/` | 配置管理模块，支持文件配置和环境变量覆盖 |
| `internal/handler/` | HTTP 处理器层，处理请求/响应逻辑 |
| `internal/model/` | 数据模型定义，包括请求/响应结构 |
| `internal/service/` | 业务逻辑层，核心重命名功能实现 |
| `internal/store/` | 存储层，内存数据存储实现 |
| `pkg/logger/` | 结构化日志工具 |
| `pkg/response/` | 统一 API 响应格式封装 |

## API 文档

### 基础路径
所有 API 端点前缀为 `/api`

### 1. 重命名任务管理

#### 创建重命名任务
- **方法**: `POST`
- **路径**: `/api/tasks`
- **描述**: 创建一个新的批量重命名任务

**请求体**:
```json
{
  "source_dir": "/path/to/directory",
  "pattern": "\\.(txt|doc)$",
  "replacement": "_backup$0",
  "recursive": true,
  "preview": false,
  "extension": ".txt",
  "max_depth": 10
}
```

**字段说明**:
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| source_dir | string | 是 | 源目录路径 |
| pattern | string | 是 | 正则匹配模式 |
| replacement | string | 否 | 替换字符串，支持正则分组引用 |
| recursive | boolean | 否 | 是否递归子目录，默认 false |
| preview | boolean | 否 | 是否为预览模式，默认 false |
| extension | string | 否 | 文件扩展名过滤，如 ".txt" |
| max_depth | int | 否 | 最大递归深度，默认 10 |

**成功响应** (201):
```json
{
  "code": 0,
  "message": "资源创建成功",
  "data": {
    "id": "task-xxx",
    "source_dir": "/path/to/directory",
    "pattern": "\\.(txt|doc)$",
    "status": "pending",
    "created_at": "2026-08-15T10:00:00Z"
  },
  "timestamp": "2026-08-15T10:00:00Z"
}
```

#### 列出所有任务
- **方法**: `GET`
- **路径**: `/api/tasks`
- **描述**: 获取任务列表，支持分页和过滤

**查询参数**:
| 参数 | 类型 | 说明 |
|------|------|------|
| page | int | 页码，默认 1 |
| page_size | int | 每页数量，默认 20 |
| status | string | 按状态过滤 |
| source_dir | string | 按源目录过滤 |

**成功响应** (200):
```json
{
  "code": 0,
  "message": "操作成功",
  "data": [...],
  "total": 100,
  "page": 1,
  "page_size": 20,
  "timestamp": "2026-08-15T10:00:00Z"
}
```

#### 获取任务详情
- **方法**: `GET`
- **路径**: `/api/tasks/{id}`
- **描述**: 获取单个任务的详细信息

**成功响应** (200):
```json
{
  "code": 0,
  "message": "操作成功",
  "data": {
    "id": "task-xxx",
    "status": "completed",
    "total_files": 50,
    "renamed_count": 45,
    "failed_count": 3,
    "skipped_count": 2,
    "results": [...],
    "created_at": "2026-08-15T10:00:00Z",
    "completed_at": "2026-08-15T10:00:05Z"
  },
  "timestamp": "2026-08-15T10:00:05Z"
}
```

#### 执行任务
- **方法**: `POST`
- **路径**: `/api/tasks/{id}/execute`
- **描述**: 执行指定的重命名任务

**查询参数**:
| 参数 | 类型 | 说明 |
|------|------|------|
| preview | boolean | 是否预览模式执行 |

**成功响应** (200):
```json
{
  "code": 0,
  "message": "操作成功",
  "data": { ...task详情 },
  "timestamp": "2026-08-15T10:00:05Z"
}
```

#### 删除任务
- **方法**: `DELETE`
- **路径**: `/api/tasks/{id}`
- **描述**: 删除指定任务及其日志

**成功响应** (200):
```json
{
  "code": 0,
  "message": "操作成功",
  "data": {
    "message": "任务删除成功",
    "task_id": "task-xxx"
  },
  "timestamp": "2026-08-15T10:00:00Z"
}
```

#### 获取任务统计
- **方法**: `GET`
- **路径**: `/api/tasks/{id}/stats`
- **描述**: 获取任务的执行统计信息

### 2. 快捷操作

#### 立即执行重命名
- **方法**: `POST`
- **路径**: `/api/rename`
- **描述**: 创建并立即执行一个重命名任务

**请求体**: 与创建任务相同

#### 预览重命名
- **方法**: `POST`
- **路径**: `/api/preview`
- **描述**: 预览重命名操作，不实际修改文件

### 3. 操作日志

#### 列出操作日志
- **方法**: `GET`
- **路径**: `/api/logs`
- **描述**: 获取操作日志列表

**查询参数**:
| 参数 | 类型 | 说明 |
|------|------|------|
| task_id | string | 按任务 ID 过滤 |
| operation | string | 按操作类型过滤 |
| file_path | string | 按文件路径过滤 |
| success | boolean | 按成功/失败过滤 |
| page | int | 页码 |
| page_size | int | 每页数量 |

#### 日志统计摘要
- **方法**: `GET`
- **路径**: `/api/logs/summary`
- **描述**: 获取日志统计信息

#### 清空日志
- **方法**: `DELETE`
- **路径**: `/api/logs`
- **描述**: 清空所有日志记录

### 4. 健康检查

#### 健康检查
- **方法**: `GET`
- **路径**: `/health`
- **描述**: 检查服务运行状态

**成功响应** (200):
```json
{
  "code": 0,
  "message": "操作成功",
  "data": {
    "status": "healthy",
    "message": "服务运行正常",
    "checked_at": "2026-08-15T10:00:00Z",
    "details": {
      "uptime": "1h 30m",
      "version": "1.0.0",
      "go_version": "go1.22.0",
      "num_goroutines": 5,
      "memory_alloc": 1048576,
      "processors": 4
    }
  }
}
```

#### 就绪检查
- **方法**: `GET`
- **路径**: `/ready`
- **描述**: 检查服务是否就绪处理请求

### 5. 根路径
- **方法**: `GET`
- **路径**: `/`
- **描述**: 返回 API 信息和所有可用端点

## 本地运行

### 前置条件
- Go 1.22 或更高版本
- Linux/Unix 操作系统

### 运行步骤

1. **克隆或下载项目**
```bash
# 如果使用 git
git clone <repository-url>
cd file-renamer

# 或者直接下载源代码
```

2. **编译项目**
```bash
go build ./...
```

3. **运行服务**
```bash
go run ./cmd/server
```

服务启动后，默认监听 `0.0.0.0:8080`。

4. **测试服务**
```bash
# 健康检查
curl http://localhost:8080/health

# 创建测试目录和文件
mkdir -p /tmp/test_renamer
cd /tmp/test_renamer
touch file1.txt file2.log file3.txt

# 预览重命名
curl -X POST http://localhost:8080/api/preview \
  -H "Content-Type: application/json" \
  -d '{
    "source_dir": "/tmp/test_renamer",
    "pattern": "\\.txt$",
    "replacement": "_renamed.txt"
  }'

# 执行重命名
curl -X POST http://localhost:8080/api/rename \
  -H "Content-Type: application/json" \
  -d '{
    "source_dir": "/tmp/test_renamer",
    "pattern": "\\.txt$",
    "replacement": "_renamed.txt"
  }'

# 查看日志
curl http://localhost:8080/api/logs
```

## Docker 构建和运行

### 方法一：使用构建脚本（推荐）

```bash
# 基本使用（默认参数）
./build_benzhi_docker.sh

# 自定义镜像名和标签
./build_benzhi_docker.sh my-renamer v1.0.0

# 指定平台
./build_benzhi_docker.sh file-renamer latest linux/arm64
```

### 方法二：手动构建

```bash
# 构建镜像
docker build -f benzhi.Dockerfile -t file-renamer:latest .

# 运行容器
docker run -d -p 8080:8080 --name file-renamer file-renamer:latest

# 查看日志
docker logs -f file-renamer

# 停止容器
docker stop file-renamer
docker rm file-renamer
```

### 环境变量配置

容器启动时支持以下环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| SERVER_HOST | 0.0.0.0 | 服务监听地址 |
| SERVER_PORT | 8080 | 服务端口 |
| LOG_LEVEL | info | 日志级别 (debug/info/warn/error) |
| DATA_DIR | ./data | 数据目录 |

**示例**:
```bash
docker run -d -p 9090:8080 \
  -e SERVER_PORT=8080 \
  -e LOG_LEVEL=debug \
  file-renamer:latest
```

## 测试命令示例

### 完整的 API 测试流程

```bash
# 1. 创建测试环境
mkdir -p /tmp/test_renamer
cd /tmp/test_renamer
for i in $(seq 1 10); do
  touch "document_${i}.txt"
done
for i in $(seq 1 5); do
  touch "log_${i}.log"
done

# 2. 健康检查
echo "=== 健康检查 ==="
curl -s http://localhost:8080/health | jq .

# 3. 创建重命名任务
echo "=== 创建任务 ==="
curl -s -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "source_dir": "/tmp/test_renamer",
    "pattern": "\\.txt$",
    "replacement": "_processed.txt",
    "recursive": false
  }' | jq .

# 4. 列出任务
echo "=== 任务列表 ==="
curl -s http://localhost:8080/api/tasks | jq .

# 5. 预览重命名
echo "=== 预览重命名 ==="
curl -s -X POST http://localhost:8080/api/preview \
  -H "Content-Type: application/json" \
  -d '{
    "source_dir": "/tmp/test_renamer",
    "pattern": "\\.txt$",
    "replacement": "_renamed.txt"
  }' | jq .

# 6. 执行重命名
echo "=== 执行重命名 ==="
curl -s -X POST http://localhost:8080/api/rename \
  -H "Content-Type: application/json" \
  -d '{
    "source_dir": "/tmp/test_renamer",
    "pattern": "\\.log$",
    "replacement": ".archive"
  }' | jq .

# 7. 查看日志
echo "=== 操作日志 ==="
curl -s http://localhost:8080/api/logs | jq .

# 8. 日志统计
echo "=== 日志统计 ==="
curl -s http://localhost:8080/api/logs/summary | jq .

# 9. 就绪检查
echo "=== 就绪检查 ==="
curl -s http://localhost:8080/ready | jq .

# 10. 查看 API 信息
echo "=== API 信息 ==="
curl -s http://localhost:8080/ | jq .
```

### 使用 curl 测试单个端点

```bash
# 创建任务并立即执行
curl -X POST http://localhost:8080/api/rename \
  -H "Content-Type: application/json" \
  -d '{
    "source_dir": "/home/user/documents",
    "pattern": "^IMG_(.*)\\.jpg$",
    "replacement": "Photo_$1.jpg",
    "recursive": true
  }'

# 查看指定任务
curl http://localhost:8080/api/tasks/task-xxx

# 查看任务统计
curl http://localhost:8080/api/tasks/task-xxx/stats

# 按操作类型过滤日志
curl "http://localhost:8080/api/logs?operation=rename&page=1&page_size=50"
```

## 配置说明

### 配置文件

服务启动时会尝试读取当前目录下的 `config.json` 文件。如果文件不存在，则使用默认配置。

**默认配置** (`config.json`):
```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 8080,
    "read_timeout": 10,
    "write_timeout": 30,
    "shutdown_timeout": 5,
    "max_body_size": 1048576,
    "enable_cors": true
  },
  "log": {
    "level": "info",
    "format": "json",
    "output_path": "",
    "max_size": 100,
    "max_age": 7,
    "max_backups": 3
  },
  "storage": {
    "driver": "memory",
    "max_entries": 100000,
    "data_dir": "./data",
    "backup_enabled": false
  },
  "security": {
    "enable_auth": false,
    "api_key": "",
    "rate_limit": 100,
    "allowed_hosts": ["*"]
  }
}
```

### 环境变量覆盖

环境变量优先级高于配置文件：

| 变量 | 说明 |
|------|------|
| SERVER_HOST | 服务地址 |
| SERVER_PORT | 服务端口 |
| LOG_LEVEL | 日志级别 |
| API_KEY | API 密钥（设置后启用认证） |
| DATA_DIR | 数据目录 |

## 错误码说明

| 错误码 | HTTP 状态码 | 说明 |
|--------|------------|------|
| 0 | 200 | 操作成功 |
| 1 | 201 | 资源创建成功 |
| 400 | 400 | 请求参数错误 |
| 401 | 401 | 未授权访问 |
| 403 | 403 | 禁止访问 |
| 404 | 404 | 资源不存在 |
| 409 | 409 | 资源冲突 |
| 500 | 500 | 服务器内部错误 |
| 501 | 501 | 功能未实现 |
| 503 | 503 | 服务暂不可用 |

## 许可证

本项目仅供评测和学习使用。

## 联系方式

如有问题或建议，请联系项目维护者。
