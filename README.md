# MCP Forwarder

一个基于JSON-RPC 2.0的Model Context Protocol (MCP) 服务转发工具，通过SQLite数据库存储服务链接和函数信息。

## 功能特性

- ✅ JSON-RPC 2.0协议支持
- ✅ SQLite数据库存储服务信息
- ✅ 自动服务注册和工具发现
- ✅ 请求转发和负载均衡
- ✅ RESTful API管理接口

## 架构设计

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   MCP Client    │────│   MCP Forwarder │────│ External MCP    │
│                 │    │                 │    │ Services        │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                              │
                      ┌───────────────┐
                      │ SQLite DB     │
                      │ - Services    │
                      │ - Tools       │
                      └───────────────┘
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 启动服务器

```bash
go run cmd/server/main.go
```

### 3. 注册外部MCP服务

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "bazi-service",
    "url": "http://localhost:3000/mcp",
    "description": "八字mcp 服务"
  }'
```

### 4. 发送JSON-RPC请求

```bash
curl -X POST http://localhost:8080/jsonrpc \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "method": "tools/call/example-tool",
    "params": {
      "input": "test"
    },
    "id": 1
  }'
```

## API接口

### JSON-RPC端点
- `POST /jsonrpc` - 处理JSON-RPC 2.0请求

### 管理接口
- `POST /register` - 注册新的MCP服务
- `GET /services` - 列出所有已注册的服务
- `GET /health` - 健康检查

## 数据库结构

### mcp_services 表
- `id` - 主键
- `name` - 服务名称
- `url` - 服务URL
- `description` - 服务描述
- `is_active` - 是否激活
- `created_at` - 创建时间
- `updated_at` - 更新时间

### mcp_tools 表
- `id` - 主键
- `service_id` - 外键，关联服务
- `name` - 工具名称
- `description` - 工具描述
- `input_schema` - 输入参数schema
- `created_at` - 创建时间

## 开发

### 项目结构

```
├── cmd/server/main.go      # 服务器入口
├── client/                 # JSON-RPC客户端
├── database/               # 数据库操作
├── forwarder/              # 转发器核心
├── models/                 # 数据模型
└── config/                 # 配置文件
```

### 构建

```bash
# 构建可执行文件
go build -o mcp-forwarder cmd/server/main.go

# 运行
./mcp-forwarder
```

## 许可证

MIT License