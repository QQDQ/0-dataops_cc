# Gateway 架构设计文档

## 1. 概述

Gateway 是系统的统一入口，负责：
- **路由转发**：将前端请求转发到对应的后端服务（M1-M6）
- **认证鉴权**：统一处理用户认证和权限验证
- **特殊处理**：处理需要在 Gateway 层面实现的业务逻辑（如加密、数据转换等）
- **日志记录**：统一记录请求日志和错误信息

## 2. 架构设计

### 2.1 整体架构

```
前端请求
  ↓
Gateway (8070)
  ├── 认证中间件
  ├── 特殊路由处理（MQTT配置、数据查询等）
  └── 反向代理 → 后端服务（M1-M6）
       ├── M1 Service (18001)
       ├── M3 Service (18003)
       ├── M4 Service (18004)
       └── M5 Service (18005)
```

### 2.2 核心组件

#### 2.2.1 路由层 (`internal/gateway/router`)
- **职责**：定义所有 API 路由规则
- **特点**：
  - 使用 Gin 框架
  - 支持动态路由（反向代理）
  - 支持特殊路由（Gateway 直接处理）

#### 2.2.2 反向代理层 (`internal/gateway/proxy`)
- **职责**：实现 HTTP 反向代理，自动转发请求到后端服务
- **特点**：
  - 根据路径前缀自动路由
  - 支持代理缓存（避免重复创建）
  - 自动转换 gRPC 地址为 HTTP 地址

#### 2.2.3 处理器层 (`internal/gateway/handler`)
- **职责**：实现需要在 Gateway 中处理的业务逻辑
- **特点**：
  - MQTT 配置管理（加密处理）
  - 数据查询（调用 M1 Service 内部接口）

#### 2.2.4 中间件层 (`internal/gateway/middleware`)
- **职责**：实现横切关注点
- **功能**：
  - 认证鉴权
  - 日志记录
  - CORS 处理

## 3. 路由机制

### 3.1 路由注册顺序

Gateway 的路由注册遵循以下顺序：

1. **健康检查路由**：`GET /health`
2. **API 路由组**：`/api/v1`
3. **认证中间件**：统一处理认证（如果启用）
4. **特殊路由**：需要在 Gateway 中处理的接口
5. **NoRoute 处理**：所有未匹配的路由通过反向代理转发

### 3.2 路由匹配规则

#### 3.2.1 特殊路由（Gateway 直接处理）

以下路由在 Gateway 中直接处理，不转发到后端服务：

**MQTT 配置管理**：
- `POST /api/v1/m1/mqtt/test` - 测试 MQTT 连接
- `POST /api/v1/m1/mqtt/config` - 创建 MQTT 配置
- `PUT /api/v1/m1/mqtt/config/:id` - 更新 MQTT 配置
- `GET /api/v1/m1/mqtt/config` - 获取 MQTT 配置

**数据查询**：
- `GET /api/v1/m1/data/latest` - 获取设备最新值
- `GET /api/v1/m1/data/latest/:pointId` - 获取单个点位最新值

**为什么需要特殊处理**：
- MQTT 配置：需要在 Gateway 中处理密码和证书的加密/解密
- 数据查询：需要调用 M1 Service 的内部 HTTP 接口（端口 18001）

#### 3.2.2 动态路由（反向代理）

所有其他路由都通过反向代理自动转发到对应的后端服务：

**路由映射规则**：
- `/api/v1/m1/*` → M1 Service (http://localhost:18001)
- `/api/v1/m3/*` → M3 Service (http://localhost:18003)
- `/api/v1/m4/*` → M4 Service (http://localhost:18004)
- `/api/v1/m5/*` → M5 Service (http://localhost:18005)
- `/api/v1/m6/*` → M6 Service (http://localhost:18006)

**路径转换**：
- 请求路径：`/api/v1/m1/assets`
- 移除前缀：`/assets`
- 转发到：`http://localhost:18001/assets`

### 3.3 路由冲突处理

**问题**：Gin 不允许在已有具体路径段（如 `/api/v1/m1/data`）的情况下注册通配符路由（如 `/api/v1/m1/*path`）。

**解决方案**：使用 `engine.NoRoute()` 处理所有未匹配的路由，避免冲突。

**工作原理**：
1. 先注册特殊路由（具体路径）
2. 使用 `NoRoute` 处理所有未匹配的路由
3. `NoRoute` 只处理没有被其他路由匹配的请求，不会与已注册路由冲突

## 4. 反向代理实现

### 4.1 地址转换

Gateway 配置中使用 gRPC 地址，反向代理自动转换为 HTTP 地址：

**转换规则**：
- gRPC 地址：`localhost:8001`
- HTTP 地址：`http://localhost:18001`
- **约定**：HTTP 端口 = gRPC 端口 + 10000

**实现**：
```go
func convertToHTTPAddress(grpcAddr string) string {
    // 解析端口并加 10000
    parts := strings.Split(grpcAddr, ":")
    host := parts[0]
    port := parseInt(parts[1])
    httpPort := port + 10000
    return fmt.Sprintf("http://%s:%d", host, httpPort)
}
```

### 4.2 路由匹配

反向代理根据请求路径的前缀匹配对应的后端服务：

```go
// 路由映射表
routeMap := map[string]string{
    "/api/v1/m1": "http://localhost:18001",
    "/api/v1/m3": "http://localhost:18003",
    // ...
}

// 匹配逻辑
for prefix, target := range routeMap {
    if strings.HasPrefix(path, prefix) {
        // 找到匹配的服务
        return target
    }
}
```

### 4.3 路径重写

转发请求时，移除路径前缀：

**示例**：
- 原始请求：`GET /api/v1/m1/assets`
- 匹配前缀：`/api/v1/m1`
- 转发路径：`/assets`
- 目标 URL：`http://localhost:18001/assets`

### 4.4 代理缓存

为每个后端服务缓存反向代理实例，避免重复创建：

```go
type ReverseProxy struct {
    routeMap   map[string]string
    proxyCache map[string]*httputil.ReverseProxy
    mu         sync.RWMutex
}
```

### 4.5 错误处理

- **后端服务不可用**：返回 502 Bad Gateway
- **路径不匹配**：返回 404 Not Found
- **特殊路径误代理**：记录警告日志，返回 404

## 5. 请求处理流程

### 5.1 完整流程

```
1. 前端请求 → Gateway (8070)
   ↓
2. 认证中间件（如果启用）
   ↓
3. 路由匹配
   ├── 匹配特殊路由？
   │   ├── 是 → Gateway 直接处理
   │   └── 否 → 继续
   ↓
4. NoRoute 处理（反向代理）
   ├── 路径前缀匹配？
   │   ├── 是 → 转发到对应后端服务
   │   └── 否 → 返回 404
   ↓
5. 后端服务处理
   ↓
6. 响应原样返回前端
```

### 5.2 示例：查询设备列表

```
请求：GET /api/v1/m1/assets
  ↓
Gateway 路由匹配：
  - 不是特殊路由
  - 匹配前缀 /api/v1/m1
  ↓
反向代理：
  - 目标：http://localhost:18001
  - 路径：/assets
  ↓
转发请求：GET http://localhost:18001/assets
  ↓
M1 Service 处理
  ↓
响应返回前端
```

### 5.3 示例：MQTT 配置测试

```
请求：POST /api/v1/m1/mqtt/test
  ↓
Gateway 路由匹配：
  - 匹配特殊路由 /api/v1/m1/mqtt/test
  ↓
Gateway 直接处理：
  - 调用 handler.TestMqttConnection()
  - 测试 MQTT 连接
  ↓
返回响应给前端
```

## 6. 配置说明

### 6.1 服务地址配置

```yaml
services:
  # 后端服务地址配置（gRPC 地址）
  # Gateway 会自动将 gRPC 地址转换为 HTTP 地址进行反向代理
  # 转换规则：HTTP 端口 = gRPC 端口 + 10000
  m1Service: "localhost:8001"  # 对应 HTTP: http://localhost:18001
  m3Service: "localhost:8003"  # 对应 HTTP: http://localhost:18003
  m4Service: "localhost:8004"  # 对应 HTTP: http://localhost:18004
  m5Service: "localhost:8005"  # 对应 HTTP: http://localhost:18005
```

### 6.2 安全配置

```yaml
security:
  # AES-256 加密密钥（32字节，Base64编码）
  # 用于加密敏感数据（如 MQTT 密码、证书）
  encryptionKey: "MTIzNDU2Nzg5MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTI="
```

### 6.3 认证配置

```yaml
jwt:
  secret: "your-secret-key-change-in-production"
  expiration: "24h"

server:
  disableAuth: false  # 是否禁用认证（开发环境可设为 true）
```

## 7. 设计决策

### 7.1 为什么使用反向代理？

**目标**：实现"新增接口无需修改 Gateway 代码"

**方案**：
- ✅ 反向代理 + 动态路由：自动透传所有未匹配的路由
- ❌ 手动注册每个路由：需要为每个接口写代码

**优势**：
- 代码量减少：从 100+ 行路由代码减少到 10 行
- 维护成本低：Gateway 只负责路由和特殊处理
- 扩展性好：新增服务只需在配置中添加地址

### 7.2 为什么使用 NoRoute 而不是通配符路由？

**问题**：Gin 不允许在已有具体路径段的情况下注册通配符路由

**方案对比**：
- ❌ 通配符路由：`api.Any("/m1/*path", proxy)` - 会与 `/m1/data` 冲突
- ✅ NoRoute：`engine.NoRoute(proxy)` - 只处理未匹配的路由，无冲突

**优势**：
- 避免路由冲突
- 实现自动透传
- 代码更简洁

### 7.3 为什么特殊路由需要在 Gateway 处理？

**MQTT 配置管理**：
- 需要在 Gateway 中处理密码和证书的加密/解密
- 使用 AES-256 加密存储敏感数据
- 加密密钥在 Gateway 配置中管理

**数据查询**：
- 需要调用 M1 Service 的内部 HTTP 接口（端口 18001）
- 不通过反向代理，直接调用内部接口
- 减少网络跳转，提高性能

## 8. 扩展性

### 8.1 新增后端服务

**步骤**：
1. 在 `etc/gateway.yaml` 中添加服务地址：
   ```yaml
   services:
     m7Service: "localhost:8007"
   ```
2. 在 `pkg/config/config.go` 中添加配置字段（如果需要）
3. 无需修改 Gateway 代码，自动支持新服务

### 8.2 新增特殊路由

**步骤**：
1. 在 `internal/gateway/router/router.go` 的 `setupSpecialRoutes()` 中添加路由
2. 在 `internal/gateway/handler/` 中实现对应的处理函数
3. 确保路由在 `NoRoute` 之前注册

### 8.3 动态注册路由

反向代理支持运行时动态注册路由：

```go
reverseProxy.RegisterRoute("/api/v1/m7", "http://localhost:18007")
```

## 9. 性能优化

### 9.1 代理缓存

为每个后端服务缓存反向代理实例，避免重复创建：

```go
proxyCache map[string]*httputil.ReverseProxy
```

### 9.2 传输优化

```go
transport.ExpectContinueTimeout = 0
transport.ReadBufferSize = 8192
```

### 9.3 连接池

使用 `http.DefaultTransport`，自动管理连接池。

## 10. 错误处理

### 10.1 后端服务不可用

- **状态码**：502 Bad Gateway
- **日志**：记录错误信息
- **响应**：返回错误信息给前端

### 10.2 路径不匹配

- **状态码**：404 Not Found
- **日志**：记录警告信息
- **响应**：返回 "No route found" 错误

### 10.3 特殊路径误代理

- **状态码**：404 Not Found
- **日志**：记录警告信息（"Special path should not reach proxy"）
- **说明**：这种情况不应该发生，如果发生说明路由配置有问题

## 11. 监控和日志

### 11.1 日志记录

- **请求日志**：记录所有请求的路径、方法、状态码
- **错误日志**：记录代理错误、路由匹配失败等
- **调试日志**：记录代理转发的详细信息（Debug 模式）

### 11.2 健康检查

- **端点**：`GET /health`
- **响应**：`{"status": "ok"}`
- **用途**：用于负载均衡器和监控系统检查 Gateway 状态

## 12. 未来改进

### 12.1 功能增强

- [ ] 限流：为每个后端服务添加限流功能
- [ ] 熔断：实现熔断器，防止后端服务故障影响 Gateway
- [ ] 负载均衡：支持多个后端服务实例的负载均衡
- [ ] 服务发现：集成服务发现机制（如 Consul、etcd）

### 12.2 性能优化

- [ ] 请求缓存：缓存常用接口的响应
- [ ] 压缩：支持响应压缩（gzip）
- [ ] 连接复用：优化 HTTP 连接复用

### 12.3 安全增强

- [ ] API 密钥管理：支持 API 密钥认证
- [ ] IP 白名单：支持 IP 白名单功能
- [ ] 请求签名：支持请求签名验证

## 13. 总结

Gateway 采用**反向代理 + 动态路由**的架构设计，实现了：

1. **自动透传**：新增接口无需修改 Gateway 代码
2. **特殊处理**：支持需要在 Gateway 层面处理的业务逻辑
3. **易于扩展**：新增服务只需配置，无需改代码
4. **高性能**：代理缓存、连接复用等优化
5. **高可用**：错误处理、健康检查等机制

这种设计既满足了"快速迭代"的需求，又保持了代码的简洁性和可维护性。

