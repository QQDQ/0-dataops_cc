# 快速开始指南

## 前置要求

- Go 1.23+
- Docker & Docker Compose
- PostgreSQL 14+ (或使用 Docker)
- Datalayers (多模态数据库)
- protoc (用于生成 gRPC 代码，可选)

## 项目初始化

### 1. 安装依赖

```bash
cd backend
go mod download
go mod tidy
```

### 2. 生成 gRPC 代码（可选）

如果你安装了 `protoc` 和 `protoc-gen-go`：

```bash
make proto
```

或者手动安装：
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
make proto
```

### 3. 配置数据库

编辑 `etc/*.yaml` 文件，更新数据库连接信息。

## 本地开发

### 方式一：使用 Docker Compose（推荐）

1. 启动基础设施：
```bash
docker-compose -f deploy/docker-compose.yml up -d postgres datalayers
```

2. 运行服务（本地）：
```bash
# Terminal 1: Gateway
make run-gateway

# Terminal 2: M1 Service
make run-m1

# Terminal 3: M3 Service
make run-m3

# ... 其他服务
```

### 方式二：完全 Docker 化

```bash
# 构建所有镜像
make docker-build

# 启动所有服务
make docker-up

# 查看日志
docker-compose -f deploy/docker-compose.yml logs -f

# 停止服务
make docker-down
```

## 构建

```bash
# 构建所有服务
make build-all

# 构建单个服务
make build-gateway
make build-m1
# ...
```

## 项目结构说明

```
backend/
├── cmd/              # 服务入口
│   ├── gateway/      # API Gateway
│   ├── m1-service/   # M1 服务
│   └── ...
├── internal/         # 内部实现
│   ├── gateway/      # Gateway 实现
│   ├── m1/           # M1 实现
│   └── ...
├── pkg/              # 共享包
│   ├── logger/       # 日志
│   ├── config/       # 配置
│   └── ...
├── api/              # gRPC Proto 定义
├── deploy/           # 部署配置
└── etc/              # 配置文件
```

## 开发注意事项

1. **业务逻辑未实现**：当前框架代码中的业务逻辑都是 TODO，需要根据 PRD 逐步实现。

2. **gRPC 代码生成**：首次运行前需要生成 proto 代码，然后取消注释 `server.go` 中的服务注册代码。

3. **数据库迁移**：需要在 `dal/dal.go` 中实现 `AutoMigrate` 函数。

4. **配置管理**：所有服务的配置都在 `etc/` 目录下，生产环境请使用环境变量或配置中心。

## 下一步

1. 实现 M1 服务的业务逻辑（资产建模）
2. 实现数据库模型和迁移
3. 实现 Gateway 的 gRPC 客户端调用
4. 逐步完善其他服务

## 常见问题

### Q: 如何添加新的 API 端点？

A: 在对应的 `internal/gateway/handler/*_handler.go` 中添加处理方法，然后在 `internal/gateway/router/router.go` 中注册路由。

### Q: 如何添加新的服务？

A: 
1. 创建 `cmd/{service}/main.go`
2. 创建 `internal/{service}/server.go`
3. 创建 `internal/{service}/logic/service.go`
4. 创建 `internal/{service}/dal/dal.go`
5. 在 `deploy/docker-compose.yml` 中添加服务配置

### Q: 如何调试？

A: 使用 Go 的调试工具（如 Delve）或直接在代码中添加日志。

