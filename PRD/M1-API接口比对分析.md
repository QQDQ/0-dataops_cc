# M1 API 接口比对分析

> 版本：v1.0  
> 日期：2024-11-17  
> 目的：比对文档定义、实际实现和前端 OpenAPI 定义的差异，明确需要改动的地方

---

## 1. 比对概览

### 1.1 数据源

- **文档定义**：`PRD/M1-MQTT数据处理API文档.md`
- **实际实现**：`backend/internal/gateway/handler/` 和 `backend/internal/m1/`
- **前端定义**：`dashboard/openapi-m1.yaml`

### 1.2 比对范围

- MQTT 配置管理 API
- 数据查询 API
- 资产/模板/映射规则 API（前端定义 vs 实际实现）

---

## 2. MQTT 配置管理 API 比对

### 2.1 测试 MQTT 连接

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `POST /api/v1/m1/mqtt/test` | `POST /api/v1/m1/mqtt/test` | `POST /m1/mqtt/test` | ✅ 一致 |
| **请求体字段** | `host, port, username, password, clientId, qos, ssl, insecureSkipVerify, certificationRaw, privateKeyRaw, rootCARaw` | `host, port, username, password, clientId, qos, ssl, insecureSkipVerify, certificationRaw, privateKeyRaw, rootCARaw` | `host, port, username, password, clientId, qos, ssl, caCert, clientCert, clientKey` | ⚠️ 字段名不一致 |
| **响应格式** | `{code, message, data: {connected, latency}}` | `{code, message, data: {connected, latency}}` | `{code, message, data: {success, message}}` | ⚠️ 响应结构不一致 |
| **错误码** | `2001` (MQTT连接失败) | `2001` (CodeMQTTConnectionFailed) | 未定义 | ✅ 一致 |

**差异说明**：

1. **TLS 证书字段名不一致**：
   - 文档/实现：`certificationRaw`, `privateKeyRaw`, `rootCARaw`
   - 前端定义：`caCert`, `clientCert`, `clientKey`
   - **需要统一**：建议使用文档/实现的命名（更明确）

2. **响应结构不一致**：
   - 文档/实现：`{connected: bool, latency: string}`
   - 前端定义：`{success: bool, message: string}`
   - **需要统一**：建议使用文档/实现的格式（包含延迟信息）

### 2.2 创建 MQTT 配置

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `POST /api/v1/m1/mqtt/config` | `POST /api/v1/m1/mqtt/config` | `PUT /m1/mqtt/config` | ⚠️ HTTP 方法不一致 |
| **请求体字段** | `name, host, port, username, password, clientId, qos, ssl, insecureSkipVerify, certificationRaw, privateKeyRaw, rootCARaw` | `name, host, port, username, password, clientId, qos, ssl, insecureSkipVerify, certificationRaw, privateKeyRaw, rootCARaw` | `id, name, host, port, username, password, clientId, qos, ssl, caCert, clientCert, clientKey` | ⚠️ 字段不一致 |
| **响应字段** | `id, name, host, port, username, clientId, qos, ssl, insecureSkipVerify, hasCertification, hasPrivateKey, hasRootCA, status, createdAt, updatedAt` | `id, name, host, port, username, clientId, qos, ssl, insecureSkipVerify, hasCertification, hasPrivateKey, hasRootCA, status, createdAt, updatedAt` | 未详细定义 | ✅ 基本一致 |

**差异说明**：

1. **HTTP 方法不一致**：
   - 文档/实现：`POST`（创建）
   - 前端定义：`PUT`（更新）
   - **需要统一**：建议使用 `POST` 创建，`PUT` 更新（RESTful 规范）

2. **请求体字段不一致**：
   - 文档/实现：包含 `name` 字段（必填），TLS 字段名为 `certificationRaw`, `privateKeyRaw`, `rootCARaw`
   - 前端定义：包含 `id` 字段，TLS 字段名为 `caCert`, `clientCert`, `clientKey`
   - **需要统一**：创建接口不应包含 `id`（由后端生成），TLS 字段名需要统一

### 2.3 更新 MQTT 配置

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `PUT /api/v1/m1/mqtt/config/{id}` | `PUT /api/v1/m1/mqtt/config/:id` | `PUT /m1/mqtt/config` | ⚠️ 路径参数不一致 |
| **路径参数** | `id` (UUID) | `id` (路径参数) | 无路径参数 | ⚠️ 不一致 |
| **请求体** | 所有字段可选 | 所有字段可选 | 完整配置对象 | ✅ 一致 |

**差异说明**：

1. **路径参数不一致**：
   - 文档/实现：`PUT /api/v1/m1/mqtt/config/{id}`（路径参数）
   - 前端定义：`PUT /m1/mqtt/config`（无路径参数，id 在请求体中）
   - **需要统一**：建议使用路径参数（RESTful 规范）

### 2.4 获取 MQTT 配置

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `GET /api/v1/m1/mqtt/config` | `GET /api/v1/m1/mqtt/config` | `GET /m1/mqtt/config` | ✅ 一致 |
| **响应** | `{code, message, data: MqttConfigResponse \| null}` | `{code, message, data: MqttConfigResponse}` | `{code, message, data: MqttConfig \| null}` | ✅ 基本一致 |

**差异说明**：

- 文档和实现一致，前端定义也基本一致（字段名略有不同，但结构相同）

### 2.5 删除 MQTT 配置

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `DELETE /api/v1/m1/mqtt/config/{id}` | ❌ 未实现 | ❌ 未定义 | ⚠️ 待实现 |

**差异说明**：

- 文档中定义了删除接口，但实际代码和前端定义中都未实现
- **需要实现**：删除接口

### 2.6 MQTT 状态查询

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `GET /api/v1/m1/mqtt/status` | ❌ 未实现 | `GET /m1/mqtt/stats` | ⚠️ 路径和实现不一致 |

**差异说明**：

1. **路径不一致**：
   - 文档：`/api/v1/m1/mqtt/status`
   - 前端：`/m1/mqtt/stats`
   - **需要统一**：建议使用 `/mqtt/stats`（更符合 RESTful 命名）

2. **响应结构不一致**：
   - 文档：`{connected, status, subscribedTopics}`
   - 前端：`{connected, status, messagePerSecond, messageInRate, subscriptionCount, totalMessages, lastMessageTime, uptimeSeconds}`
   - **需要统一**：前端定义更详细，建议采用前端的响应结构

---

## 3. 数据查询 API 比对

### 3.1 获取设备所有点位最新值

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `GET /api/v1/m1/data/latest?assetId={assetId}` | `GET /api/v1/m1/data/latest?assetId={assetId}` | ❌ 未定义 | ✅ 一致 |
| **查询参数** | `assetId` (必填) | `assetId` (必填) | - | ✅ 一致 |
| **响应格式** | `{code, message, data: {assetId, values: {pointId: {value, timestamp, quality}}}}` | `{code, message, data: {assetId, values: {pointId: {value, timestamp, quality}}}}` | - | ✅ 一致 |

**差异说明**：

- 文档和实现一致，前端未定义此接口
- **建议**：前端需要添加此接口定义

### 3.2 获取单个点位最新值

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **路径** | `GET /api/v1/m1/data/latest/{pointId}` | `GET /api/v1/m1/data/latest/:pointId` | ❌ 未定义 | ✅ 一致 |
| **路径参数** | `pointId` | `pointId` | - | ✅ 一致 |
| **响应格式** | `{code, message, data: {pointId, value, timestamp, quality}}` | `{code, message, data: {pointId, value, timestamp, quality}}` | - | ✅ 一致 |

**差异说明**：

- 文档和实现一致，前端未定义此接口
- **建议**：前端需要添加此接口定义

---

## 4. 响应格式比对

### 4.1 统一响应格式

| 项目 | 文档定义 | 实际实现 | 前端定义 | 状态 |
|------|---------|---------|---------|------|
| **成功响应** | `{code: 0, message: "ok", data: {...}, timestamp: ...}` | `{code: 0, message: "success", data: {...}}` | `{code: 200, message: "success", data: {...}, timestamp: ...}` | ⚠️ 不一致 |
| **错误响应** | `{code: 1001, message: "...", data: null, timestamp: ...}` | `{code: 1001, message: "..."}` | `{code: 1001, message: "...", data: null, timestamp: ...}` | ⚠️ 不一致 |

**差异说明**：

1. **成功码不一致**：
   - 文档/实现：`code: 0`
   - 前端定义：`code: 200`
   - **需要统一**：建议使用 `code: 0`（业务成功码）

2. **成功消息不一致**：
   - 文档：`message: "ok"`
   - 实现：`message: "success"`
   - 前端：`message: "success"`
   - **需要统一**：建议使用 `"success"`

3. **timestamp 字段**：
   - 文档/前端：包含 `timestamp` 字段
   - 实现：不包含 `timestamp` 字段
   - **需要统一**：建议添加 `timestamp` 字段

4. **错误响应 data 字段**：
   - 文档/前端：`data: null`
   - 实现：不包含 `data` 字段
   - **需要统一**：建议错误响应也包含 `data: null`

### 4.2 错误码定义

| 错误码 | 文档定义 | 实际实现 | 状态 |
|--------|---------|---------|------|
| `0` | 成功 | `CodeSuccess = 0` | ✅ 一致 |
| `1001` | 参数错误 | `CodeInvalidParams = 1001` | ✅ 一致 |
| `1002` | 资源不存在 | `CodeResourceNotFound = 1002` | ✅ 一致 |
| `1003` | 资源已存在 | `CodeResourceExists = 1003` | ✅ 一致 |
| `2001` | MQTT 连接失败 | `CodeMQTTConnectionFailed = 2001` | ✅ 一致 |
| `2002` | MQTT 配置无效 | `CodeMQTTConfigInvalid = 2002` | ✅ 一致 |
| `5000` | 内部服务器错误 | `CodeInternalError = 5000` | ✅ 一致 |

**差异说明**：

- 错误码定义完全一致 ✅

---

## 5. 资产/模板/映射规则 API 比对

### 5.1 前端定义的接口（openapi-m1.yaml）

**资产相关**：
- `GET /m1/assets` - 获取资产树
- `GET /m1/assets/{id}` - 获取单个资产节点
- `PUT /m1/assets/{id}` - 更新资产节点
- `DELETE /m1/assets/{id}` - 删除资产节点
- `POST /m1/assets/groups` - 创建组节点
- `POST /m1/assets/devices` - 创建设备节点
- `POST /m1/assets/{id}/move` - 移动资产节点

**模板相关**：
- `GET /m1/templates` - 获取设备模板列表（支持分页和关键字过滤）
- `POST /m1/templates` - 创建设备模板
- `GET /m1/templates/{id}` - 获取单个设备模板
- `PUT /m1/templates/{id}` - 更新设备模板
- `DELETE /m1/templates/{id}` - 删除设备模板
- `POST /m1/templates/{id}/create-device` - 从模板创建设备

**映射规则相关**：
- `POST /m1/validate/mapping` - 验证 IoT 映射表达式

### 5.2 实际实现状态

**资产相关**：
- `ListAssets()` - ✅ 已定义，但返回 TODO
- `GetAsset()` - ✅ 已定义，但返回 TODO
- `CreateAsset()` - ✅ 已定义，但返回 TODO
- `UpdateAsset()` - ✅ 已定义，但返回 TODO
- `DeleteAsset()` - ✅ 已定义，但返回 TODO

**模板相关**：
- `ListTemplates()` - ✅ 已定义，但返回 TODO
- `GetTemplate()` - ✅ 已定义，但返回 TODO
- `CreateTemplate()` - ✅ 已定义，但返回 TODO
- `UpdateTemplate()` - ✅ 已定义，但返回 TODO
- `DeleteTemplate()` - ✅ 已定义，但返回 TODO
- `CreateDeviceFromTemplate()` - ✅ 已定义，但返回 TODO

**映射规则相关**：
- `GetMappingRules()` - ✅ 已定义，但返回 TODO
- `CreateMappingRule()` - ✅ 已定义，但返回 TODO
- `UpdateMappingRule()` - ✅ 已定义，但返回 TODO
- `DeleteMappingRule()` - ✅ 已定义，但返回 TODO

**差异说明**：

1. **路由路径不一致**：
   - 前端定义：`/m1/assets/groups`, `/m1/assets/devices`, `/m1/assets/{id}/move`
   - 实际实现：未定义这些路由（通过反向代理自动转发）
   - **说明**：这些路由会通过反向代理转发到 M1 Service，需要在 M1 Service 中实现

2. **分页和过滤**：
   - 前端定义：`GET /m1/templates` 支持 `page`, `pageSize`, `keyword` 查询参数
   - 实际实现：未定义查询参数处理
   - **需要实现**：M1 Service 需要支持分页和关键字过滤

3. **验证映射接口**：
   - 前端定义：`POST /m1/validate/mapping`
   - 实际实现：未定义
   - **需要实现**：此接口需要在 M1 Service 中实现

---

## 6. 需要改动的地方

### 6.1 响应格式统一

**问题**：实际实现的响应格式与文档/前端定义不一致

**改动**：
1. 添加 `timestamp` 字段到响应结构
2. 错误响应添加 `data: null` 字段
3. 统一成功消息为 `"success"`

**影响文件**：
- `backend/pkg/httpresponse/response.go`

### 6.2 TLS 证书字段名统一

**问题**：文档/实现使用 `certificationRaw`, `privateKeyRaw`, `rootCARaw`，前端使用 `caCert`, `clientCert`, `clientKey`

**建议**：
- **方案 A**：统一使用文档/实现的命名（更明确）
  - `certificationRaw` → 客户端证书
  - `privateKeyRaw` → 客户端私钥
  - `rootCARaw` → CA 根证书
- **方案 B**：统一使用前端的命名（更简洁）
  - `clientCert` → 客户端证书
  - `clientKey` → 客户端私钥
  - `caCert` → CA 根证书

**推荐**：方案 A（文档/实现的命名更明确，`certificationRaw` 比 `clientCert` 更清晰）

### 6.3 MQTT 配置 API 路径和方法统一

**问题**：
1. 创建接口：文档/实现使用 `POST`，前端使用 `PUT`
2. 更新接口：文档/实现使用路径参数 `{id}`，前端使用请求体中的 `id`

**建议**：
- 创建：`POST /api/v1/m1/mqtt/config`（RESTful 规范）
- 更新：`PUT /api/v1/m1/mqtt/config/{id}`（路径参数，RESTful 规范）

**前端需要改动**：
- 创建接口改为 `POST`
- 更新接口改为 `PUT /m1/mqtt/config/{id}`，`id` 从请求体移到路径参数

### 6.4 缺失接口实现

**需要实现的接口**：

1. **删除 MQTT 配置**：
   - `DELETE /api/v1/m1/mqtt/config/{id}`
   - 文档已定义，但代码和前端都未实现

2. **MQTT 状态查询**：
   - `GET /api/v1/m1/mqtt/stats`（建议使用 `/stats` 而不是 `/status`）
   - 文档定义为 `/status`，前端定义为 `/stats`，代码未实现
   - 响应结构采用前端定义（更详细）

3. **验证映射表达式**：
   - `POST /api/v1/m1/validate/mapping`
   - 前端已定义，但代码未实现

### 6.5 资产/模板接口路径对齐

**问题**：前端定义的路径与反向代理的路径需要对齐

**说明**：
- 前端定义：`/m1/assets/groups`, `/m1/assets/devices`, `/m1/assets/{id}/move`
- 这些路径会通过反向代理转发到 M1 Service
- M1 Service 需要实现这些接口

**需要实现**：
- M1 Service 需要实现所有前端定义的接口
- 支持分页、过滤等查询参数

### 6.6 响应格式添加 timestamp

**问题**：实际实现缺少 `timestamp` 字段

**改动**：
```go
type Response struct {
    Code      int         `json:"code"`
    Message   string      `json:"message,omitempty"`
    Data      interface{} `json:"data,omitempty"`
    Timestamp int64       `json:"timestamp"`  // 新增
}
```

**影响文件**：
- `backend/pkg/httpresponse/response.go`

---

## 7. 优先级建议

### 7.1 高优先级（必须修复）

1. **响应格式统一**：添加 `timestamp` 字段，统一错误响应格式
2. **TLS 证书字段名统一**：统一字段命名（建议使用文档/实现的命名）
3. **MQTT 配置 API 路径和方法统一**：创建用 `POST`，更新用 `PUT /{id}`

### 7.2 中优先级（建议修复）

1. **实现删除 MQTT 配置接口**：`DELETE /api/v1/m1/mqtt/config/{id}`
2. **实现 MQTT 状态查询接口**：`GET /api/v1/m1/mqtt/stats`
3. **实现验证映射表达式接口**：`POST /api/v1/m1/validate/mapping`

### 7.3 低优先级（后续完善）

1. **实现资产/模板/映射规则的完整业务逻辑**（当前都是 TODO）
2. **支持分页和过滤查询参数**
3. **添加更多监控指标接口**

---

## 8. 前端 OpenAPI 需要更新的地方

### 8.1 路径前缀

**当前**：`/m1/...`  
**应该**：`/api/v1/m1/...`（与 Gateway 路由一致）

### 8.2 MQTT 配置 API

1. **创建接口**：
   - 当前：`PUT /m1/mqtt/config`
   - 应该：`POST /m1/mqtt/config`

2. **更新接口**：
   - 当前：`PUT /m1/mqtt/config`（无路径参数）
   - 应该：`PUT /m1/mqtt/config/{id}`（路径参数）

3. **TLS 证书字段**：
   - 当前：`caCert`, `clientCert`, `clientKey`
   - 应该：`certificationRaw`, `privateKeyRaw`, `rootCARaw`（或统一为其他命名）

### 8.3 测试连接响应

**当前**：`{success: bool, message: string}`  
**应该**：`{connected: bool, latency: string}`

### 8.4 MQTT 状态接口

**当前**：`GET /m1/mqtt/stats`  
**应该**：`GET /m1/mqtt/stats`（路径正确，但需要实现）

### 8.5 响应格式

**当前**：`{code: 200, message: "success", data: {...}, timestamp: ...}`  
**应该**：`{code: 0, message: "success", data: {...}, timestamp: ...}`（code 改为 0）

### 8.6 缺失接口

需要添加：
- `GET /m1/data/latest?assetId={assetId}` - 获取设备所有点位最新值
- `GET /m1/data/latest/{pointId}` - 获取单个点位最新值
- `DELETE /m1/mqtt/config/{id}` - 删除 MQTT 配置

---

## 9. 总结

### 9.1 一致性检查结果

| 类别 | 文档 vs 实现 | 实现 vs 前端 | 文档 vs 前端 |
|------|------------|-------------|-------------|
| **MQTT 配置 API** | ✅ 基本一致 | ⚠️ 部分不一致 | ⚠️ 部分不一致 |
| **数据查询 API** | ✅ 一致 | ⚠️ 前端未定义 | ⚠️ 前端未定义 |
| **响应格式** | ⚠️ 缺少 timestamp | ⚠️ code 不一致 | ⚠️ code 不一致 |
| **错误码** | ✅ 一致 | ✅ 一致 | ✅ 一致 |

### 9.2 主要问题

1. **响应格式不统一**：缺少 `timestamp` 字段，错误响应格式不一致
2. **TLS 证书字段名不一致**：文档/实现 vs 前端
3. **MQTT 配置 API 路径/方法不一致**：创建和更新的方法/路径需要统一
4. **缺失接口**：删除配置、状态查询、验证映射等接口未实现
5. **前端 OpenAPI 定义不完整**：缺少数据查询接口定义

### 9.3 建议行动

1. **立即修复**：响应格式统一、TLS 字段名统一、API 路径/方法统一
2. **尽快实现**：删除配置、状态查询、验证映射接口
3. **前端更新**：更新 OpenAPI 定义，添加缺失接口，统一字段命名

---

> **文档版本**：v1.0  
> **最后更新**：2024-11-17  
> **维护者**：EMQX DataOps Team

