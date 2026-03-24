# EMQX Industrial DataOps Backend

工业数据运营平台后端服务

## 架构概览

本项目采用微服务架构，包含以下服务：

- **gateway**: API 网关服务，统一入口
- **m1-service**: 工业数据建模服务 (UNS Engine，包含关系管理)
- **m3-service**: 多模态数据管理服务（可选扩展）
- **m4-service**: 工作流引擎服务（可选扩展）
- **m5-service**: 数据分析与可视化服务
- **m6-service**: AI 运维智能体服务（暂不实现，由 Python 服务提供）

## 技术栈

- Go 1.23
- Gin (HTTP 框架)
- gRPC (服务间通信)
- GORM + PostgreSQL (数据持久化)
- Datalayers (多模态数据库)
- OpenTelemetry (分布式追踪)
- JWT (认证)

## 项目结构

```
backend/
├── cmd/                    # 服务入口
│   ├── gateway/
│   ├── m1-service/
│   ├── m3-service/
│   ├── m4-service/
│   └── m5-service/
├── internal/               # 内部实现
│   ├── gateway/
│   ├── m1/
│   ├── m3/
│   ├── m4/
│   └── m5/
├── pkg/                    # 共享包
│   ├── logger/
│   ├── httpresponse/
│   ├── jwt/
│   ├── config/
│   └── grpc/
├── api/                    # gRPC Proto 定义
│   ├── m1/
│   ├── m3/
│   ├── m4/
│   └── m5/
├── deploy/                 # 部署配置
│   ├── docker/
│   └── docker-compose.yml
├── etc/                    # 配置文件模板
└── Makefile
```

## 快速开始

### 前置要求

- Go 1.23+
- Docker & Docker Compose
- PostgreSQL 14+
- Datalayers (多模态数据库)
- protoc (用于生成 gRPC 代码)

> **⚠️ 首次使用？** 请先查看 [SETUP.md](./SETUP.md) 配置开发环境

### 本地开发

1. **配置开发环境**（首次使用）：
```bash
# 查看环境配置指南
cat SETUP.md

# 或运行环境检查脚本
./check-env.sh
```

2. 安装依赖：
```bash
go mod download
go mod tidy
```

3. 启动基础设施（PostgreSQL, Datalayers）：
```bash
docker-compose -f deploy/docker-compose.yml up -d postgres datalayers
```

4. 运行服务：
```bash
# 运行 Gateway
make run-gateway

# 运行 M1 服务
make run-m1

# 运行其他服务...
```

### 构建

```bash
# 构建所有服务
make build

# 构建单个服务
make build-gateway
```

### Docker 部署

```bash
# 构建所有镜像
make docker-build

# 启动所有服务
docker-compose -f deploy/docker-compose.yml up -d
```

## 开发规范

- 遵循 Go 标准项目布局
- 使用 gRPC 进行服务间通信
- 统一错误处理和日志记录
- 配置文件使用 YAML 格式

## License

Copyright © EMQX

