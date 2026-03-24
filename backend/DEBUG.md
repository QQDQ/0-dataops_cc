# M1 调试环境设置指南

## 快速回答

**不需要重新编译**，直接使用 `go run` 进行本地开发即可。只有在需要 Docker 部署时才需要重新构建镜像。

---

## 方式一：本地开发（推荐，适合调试）

### 1. 启动基础设施（Docker）

```bash
cd backend
# 只启动 PostgreSQL 和 Datalayers（不启动 Go 服务）
docker-compose -f deploy/docker-compose.yml up -d postgres datalayers emqx
```

### 2. 运行 Gateway（本地）

```bash
# Terminal 1
cd backend
make run-gateway
# 或直接运行
go run ./cmd/gateway -c etc/gateway.yaml
```

Gateway 会在 `http://localhost:8070` 启动（根据 `etc/gateway.yaml` 配置）。

### 3. 运行 M1 Service（本地）

```bash
# Terminal 2
cd backend
make run-m1
# 或直接运行
go run ./cmd/m1-service -c etc/m1-service.yaml
```

M1 Service 会在 `localhost:8001` 启动（gRPC 端口）。

### 4. 验证服务

```bash
# 检查 Gateway 健康状态
curl http://localhost:8070/health

# 检查 M1 API（需要先实现）
curl http://localhost:8070/api/v1/assets
```

---

## 方式二：完全 Docker 化（适合测试部署）

### 1. 重新构建镜像（代码已变更）

```bash
cd backend
# 重新构建所有镜像
make docker-build

# 或只构建特定服务
docker-compose -f deploy/docker-compose.yml build gateway m1-service
```

### 2. 启动所有服务

```bash
# 启动所有服务（包括基础设施和 Go 服务）
docker-compose -f deploy/docker-compose.yml up -d

# 查看日志
docker-compose -f deploy/docker-compose.yml logs -f gateway
docker-compose -f deploy/docker-compose.yml logs -f m1-service
```

### 3. 停止服务

```bash
docker-compose -f deploy/docker-compose.yml down
```

---

## 调试技巧

### 1. 查看日志

**本地开发**：
- Gateway 日志：控制台输出（`log/gateway.log`）
- M1 Service 日志：控制台输出（`log/m1-service.log`）

**Docker 方式**：
```bash
# 查看所有服务日志
docker-compose -f deploy/docker-compose.yml logs -f

# 查看特定服务日志
docker-compose -f deploy/docker-compose.yml logs -f gateway
docker-compose -f deploy/docker-compose.yml logs -f m1-service
```

### 2. 修改代码后

**本地开发**：
- 直接停止服务（Ctrl+C），然后重新运行 `make run-xxx`
- 或使用 `air` 等热重载工具（需要安装）

**Docker 方式**：
- 需要重新构建镜像：`docker-compose build xxx`
- 然后重启服务：`docker-compose up -d xxx`

### 3. 调试数据库连接

```bash
# 检查 PostgreSQL 连接
docker exec -it dataops-postgres psql -U dataops -d dataops

# 检查 Datalayers 连接（需要安装 Datalayers 客户端）
# 或通过 HTTP API
curl http://localhost:8360/health
```

### 4. 端口映射

| 服务 | 本地端口 | Docker 端口 | 说明 |
|------|---------|------------|------|
| Gateway | 8070 | 8070 | HTTP API |
| M1 Service | 8001 | 8001 | gRPC |
| PostgreSQL | 5432 | 5432 | 数据库 |
| Datalayers | 8360 | 8360 | gRPC |
| Datalayers | 8361 | 8361 | HTTP |
| EMQX | 1883 | 1883 | MQTT |
| EMQX | 18083 | 18083 | Dashboard |

---

## 常见问题

### Q: 为什么 Gateway 启动失败？

**可能原因**：
1. 端口被占用：检查 `8070` 端口是否被占用
2. 配置文件路径错误：确保 `etc/gateway.yaml` 存在
3. 依赖服务未启动：确保 PostgreSQL 已启动

**解决方法**：
```bash
# 检查端口占用
lsof -i :8070

# 检查配置文件
cat etc/gateway.yaml

# 检查 PostgreSQL
docker ps | grep postgres
```

### Q: M1 Service 无法连接数据库？

**检查**：
1. PostgreSQL 是否启动：`docker ps | grep postgres`
2. 配置文件中的数据库连接信息是否正确
3. 网络是否可达（本地开发时使用 `localhost`，Docker 内使用服务名）

### Q: 如何查看实时日志？

**本地开发**：
- 日志直接输出到控制台
- 或查看日志文件：`tail -f log/gateway.log`

**Docker**：
```bash
docker-compose -f deploy/docker-compose.yml logs -f --tail=100 gateway
```

### Q: 修改代码后需要重新编译吗？

**本地开发**：不需要，直接 `go run` 即可

**Docker**：需要重新构建镜像

---

## 推荐工作流程

1. **开发阶段**：使用方式一（本地开发）
   - 启动基础设施：`docker-compose up -d postgres datalayers emqx`
   - 本地运行服务：`make run-gateway` 和 `make run-m1`
   - 修改代码后直接重启服务

2. **测试阶段**：使用方式二（Docker）
   - 构建镜像：`make docker-build`
   - 启动所有服务：`docker-compose up -d`
   - 测试完整流程

3. **生产部署**：使用 Docker Compose 或 Kubernetes

---

## 下一步

1. ✅ 基础设施已启动（PostgreSQL, Datalayers, EMQX）
2. ✅ Gateway 和 M1 Service 代码已更新（移除 M2）
3. ⏭️ 开始实现 M1 的业务逻辑

现在可以直接运行服务进行调试了！

