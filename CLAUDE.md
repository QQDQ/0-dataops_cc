# EMQX Industrial DataOps Platform - Claude 开发指南

> 本文档专为 Claude Code 设计，帮助 AI 助手快速理解项目架构、技术栈和开发规范

## 📋 项目概览

**EMQX Industrial DataOps** 是一个 AI 原生的工业数据运营平台，旨在解决工业企业面临的"数据孤岛"问题。该平台首次将工业场景的**实时时序数据**、**非结构化知识库**（文档、图像）和**资产模型**三者融合，支持构建和部署真正理解业务上下文的 AI 运维智能体。

### 核心价值

- **统一数字资产建模**：构建工业资产的数字身份和数据结构（UNS 基座）
- **多维上下文映射**：将孤立的数据和知识进行语义关联
- **多模态数据融合**：统一管理时序数据、文件数据和向量数据
- **AI 运维智能体**：基于 RAG 的智能根因分析和诊断

### 业务场景

- 机器人装配诊断
- 预测性维护
- 智能根因分析（RCA）
- 交互式专家辅助

---

## 🏗️ 架构概览

### 微服务架构

本项目采用前后端分离的微服务架构：

```
┌─────────────────────────────────────────────────────────┐
│                      Frontend (Vue 3)                    │
│                  dashboard/ (Port: 8080)                 │
└────────────────────────┬────────────────────────────────┘
                         │ HTTP/REST
┌────────────────────────┼────────────────────────────────┐
│                   API Gateway (Gin)                      │
│                 backend/cmd/gateway/                     │
│                      (Port: 8888)                        │
└────────────────────────┬────────────────────────────────┘
                         │ gRPC
        ┌────────────────┼────────────────┐
        │                │                │
┌───────▼────────┐ ┌────▼─────┐ ┌───────▼────────┐
│  M1 Service    │ │M3 Service│ │  M4 Service    │
│  (UNS Engine)  │ │(多模态)   │ │  (工作流)      │
│  Port: 50051   │ │Port:50053│ │  Port: 50054   │
└───────┬────────┘ └────┬─────┘ └───────┬────────┘
        │               │                │
┌───────▼───────────────▼────────────────▼────────┐
│        PostgreSQL + Datalayers + EMQX           │
└─────────────────────────────────────────────────┘
```

### 服务职责

| 服务 | 职责 | 端口 | 技术栈 |
|------|------|------|--------|
| **Gateway** | API 网关、统一入口、JWT 认证 | 8888 | Gin + gRPC Client |
| **M1 (UNS Engine)** | 工业数据建模、资产管理、MQTT 数据接入 | 50051 | Go + gRPC + GORM + MQTT |
| **M3** | 多模态数据管理（时序、文档、向量） | 50053 | Go + Datalayers |
| **M4** | 工作流引擎、规则引擎、告警 | 50054 | Go + EKuiper |
| **M5** | 数据分析与可视化 | 50055 | Go + SQL |
| **M6** | AI 运维智能体（未来由 Python 实现） | - | Python + LangChain |

---

## 🔧 技术栈详解

### 后端技术栈 (backend/)

#### 核心框架
- **Go**: 1.24.0 (toolchain 1.24.10)
- **Gin**: 1.10.0 - HTTP 框架
- **gRPC**: 1.75.0 - 服务间通信
- **GORM**: 1.25.12 - ORM 框架

#### 数据存储
- **PostgreSQL**: 14+ - 关系型数据库（资产模型、配置）
- **Datalayers**: 多模态数据库（时序数据、文档、向量）
- **EMQX**: MQTT Broker - 实时数据接入

#### 关键依赖
- **paho.mqtt.golang**: 1.5.1 - MQTT 客户端
- **OpenTelemetry**: 分布式追踪
- **JWT**: github.com/golang-jwt/jwt 3.2.2 - 认证
- **logrus**: 1.9.3 - 日志
- **Apache Arrow**: 17.0.0 - 数据处理

#### 项目结构
```
backend/
├── cmd/                      # 服务入口（main.go）
│   ├── gateway/              # Gateway 启动入口
│   ├── m1-service/           # M1 服务启动入口
│   ├── m3-service/           # M3 服务启动入口
│   ├── m4-service/           # M4 服务启动入口
│   └── m5-service/           # M5 服务启动入口
├── internal/                 # 内部业务逻辑（不对外暴露）
│   ├── gateway/
│   │   ├── dal/              # 数据访问层
│   │   ├── handler/          # HTTP 处理器
│   │   ├── middleware/       # 中间件（auth, cors, logger）
│   │   ├── model/            # 数据模型
│   │   ├── proxy/            # 反向代理
│   │   ├── router/           # 路由配置
│   │   └── server.go         # 服务启动逻辑
│   ├── m1/
│   │   ├── dal/              # 数据访问层
│   │   ├── datalayers/       # Datalayers 客户端
│   │   ├── ingestion/        # MQTT 数据接入引擎
│   │   ├── logic/            # 业务逻辑（asset, template, service）
│   │   ├── model/            # 数据模型
│   │   ├── runtime/          # 运行时缓存
│   │   └── server.go         # gRPC 服务实现
│   └── m3/, m4/, m5/         # 其他服务（类似结构）
├── pkg/                      # 公共包（可复用）
│   ├── cert/                 # 证书管理
│   ├── config/               # 配置加载
│   ├── encrypt/              # 加密工具
│   ├── grpc/                 # gRPC 客户端封装
│   ├── httpresponse/         # 统一响应格式
│   ├── jwt/                  # JWT 工具
│   ├── logger/               # 日志工具
│   └── password/             # 密码加密
├── api/                      # gRPC Proto 定义
│   ├── m1/m1.proto          # M1 接口定义
│   ├── m3/m3.proto          # M3 接口定义
│   └── ...
├── deploy/                   # 部署配置
│   ├── docker/               # Dockerfiles
│   └── docker-compose.yml    # Docker Compose 配置
├── etc/                      # 配置文件模板（YAML）
│   ├── gateway.yaml
│   ├── m1-service.yaml
│   └── ...
├── scripts/                  # 脚本
├── test/                     # 测试文件
├── Makefile                  # 构建脚本
├── go.mod / go.sum           # Go 依赖
└── README.md                 # 后端文档
```

### 前端技术栈 (dashboard/)

#### 核心框架
- **Vue**: 3.2.37 - 使用 Composition API + `<script setup>`
- **TypeScript**: 4.1.5 - 启用严格模式
- **Vite**: 4.0.0 - 构建工具
- **Element Plus**: 2.5.3 - UI 组件库
- **@element-plus/icons-vue**: 2.3.1 - 图标库

#### 路由与状态管理
- **Vue Router**: 4.1.6
- **Vuex**: 4.0.2
- **Vue I18n**: 9.1.4 - 国际化（中英文）

#### HTTP 与工具
- **Axios**: 0.24.0 - HTTP 客户端
- **lodash**: 4.17.21 - 工具函数库
- **dayjs**: 1.10.4 - 日期处理
- **@vueuse/core**: 9.1.0 - Vue Composition 工具集

#### 样式
- **SCSS/Sass**: 1.42.1 - CSS 预处理器
- CSS 变量 - 主题定制

#### 项目结构
```
dashboard/
├── src/
│   ├── api/                  # API 接口定义（按服务模块划分）
│   │   ├── request.ts        # Axios 封装（拦截器、统一错误处理）
│   │   ├── auth.ts           # 认证接口
│   │   ├── m1.ts             # M1 资产管理接口
│   │   ├── integration.ts    # 集成接口
│   │   └── monitoring.ts     # 监控接口
│   ├── assets/               # 静态资源
│   │   └── images/
│   ├── components/           # 公共组件
│   ├── i18n/                 # 国际化
│   │   ├── index.ts
│   │   └── locales/
│   │       ├── zh.ts         # 中文
│   │       └── en.ts         # 英文
│   ├── mock/                 # Mock 数据（开发模式）
│   ├── router/               # 路由配置
│   │   └── index.ts
│   ├── store/                # Vuex 状态管理
│   │   └── index.ts
│   ├── styles/               # 全局样式
│   │   ├── index.scss        # 全局样式入口
│   │   ├── variables.scss    # SCSS 变量
│   │   ├── colors.scss       # 颜色定义
│   │   └── mixins.scss       # SCSS Mixins
│   ├── types/                # TypeScript 类型定义
│   │   └── m1.ts             # M1 模块类型
│   ├── utils/                # 工具函数
│   │   ├── common.ts
│   │   ├── constants.ts
│   │   └── user.ts
│   ├── views/                # 页面组件
│   │   ├── layout/           # 主布局
│   │   │   ├── Index.vue
│   │   │   └── components/
│   │   │       ├── Header.vue
│   │   │       └── Sidebar.vue
│   │   ├── Login.vue         # 登录页
│   │   ├── m1/               # M1 工业数据建模模块
│   │   │   ├── Index.vue
│   │   │   ├── components/   # M1 子组件
│   │   │   └── data/         # 示例数据
│   │   ├── m3/, m4/, m5/, m6/  # 其他模块
│   │   ├── monitoring/       # 监控页面
│   │   ├── access-control/   # 访问控制
│   │   └── integration/      # 集成页面
│   ├── App.vue               # 根组件
│   ├── main.ts               # 入口文件
│   └── vite-env.d.ts         # Vite 类型声明
├── public/                   # 公共资源
├── index.html                # HTML 模板
├── package.json              # 依赖配置
├── tsconfig.json             # TypeScript 配置
├── vite.config.ts            # Vite 配置
├── .eslintrc.js              # ESLint 配置
├── .prettierrc               # Prettier 配置
└── README.md                 # 前端文档
```

---

## 📦 核心模块详解

### M1 - 工业数据建模（UNS Engine）

M1 是平台的基础模块，负责构建统一命名空间（UNS）和资产数字化。

#### 职责边界
✅ **M1 负责**:
- 管理工厂/车间/产线/设备的层级结构（资产树）
- 管理设备模板、参数化配置和批量实例化
- 管理资产与 IoT 数据点的映射关系（MQTT Topic → 点位）
- **MQTT 数据接入**：订阅 EMQX 数据流，解析并写入 Datalayers
- **运行时缓存**：维护所有点位的"最新值"内存缓存
- **关系管理**：管理资产与知识库、事件的关联关系（原 M2 功能）

❌ **M1 不负责**:
- 非结构化数据管理（由 M3 负责）
- 复杂流式计算（由 M4/EKuiper 负责）
- AI 模型推理（由 M6 负责）

#### 关键数据模型

**PostgreSQL 表结构**:
- `asset_nodes`: 资产节点（Group 或 Device）
- `device_templates`: 设备模板
- `iot_points`: IoT 数据点（测量点位、计算点位）
- `asset_relationships`: 资产关系（资产-知识库、资产-事件）
- `mqtt_connections`: MQTT 连接配置

**TypeScript 类型**（前端）:
```typescript
// src/types/m1.ts
interface AssetNode {
  id: string;
  parent_id?: string;
  type: 'group' | 'device';
  name: string;
  path: string;
  metadata?: Record<string, any>;
}

interface DeviceTemplate {
  id: string;
  name: string;
  description?: string;
  parameters: TemplateParameter[];
  iot_data_points: IotDataPoint[];
}

interface IotDataPoint {
  id: string;
  name: string;
  type: 'measurement' | 'computed-formula' | 'computed-window';
  data_type: 'int' | 'double' | 'bool' | 'string' | 'json';
  mapping: string;  // MQTT Topic 或公式
  payload_path?: string;  // JSONPath
}
```

#### M1 数据流

```
EMQX (MQTT Broker)
    │
    │ MQTT Subscribe (≤1000 Topics)
    ▼
┌─────────────────────────────────────┐
│  M1 Ingestion Engine                │
│  • Topic → PointRef 索引            │
│  • Payload 解析（JSON/其他）         │
│  • 数据类型转换                      │
└─────────────┬───────────────────────┘
              │
      ┌───────┴────────┐
      │                │
      ▼                ▼
┌──────────┐    ┌─────────────┐
│Datalayers│    │Runtime Cache│
│时序数据库 │    │ (sync.Map)  │
└──────────┘    └─────────────┘
      │                │
      │                ▼
      │         ┌─────────────────┐
      │         │  HTTP API       │
      │         │ /api/m1/points/ │
      │         │    latest       │
      │         └─────────────────┘
      ▼
┌──────────────────────┐
│  M3 / M4 / M6        │
│  (历史数据查询)       │
└──────────────────────┘
```

#### M1 API 端点（部分）

**HTTP REST (Gateway 代理)**:
```
GET    /api/m1/assets/tree          # 获取资产树
GET    /api/m1/assets/list          # 资产列表（分页）
POST   /api/m1/assets/groups        # 创建组节点
POST   /api/m1/assets/devices       # 创建设备节点
PATCH  /api/m1/assets/{id}          # 更新资产
DELETE /api/m1/assets/{id}          # 删除资产

GET    /api/m1/templates            # 模板列表
POST   /api/m1/templates            # 创建模板
POST   /api/m1/templates/{id}/instantiate  # 模板实例化

GET    /api/m1/points/{asset_id}    # 获取设备点位
POST   /api/m1/points               # 创建点位
PATCH  /api/m1/points/{id}          # 更新点位

GET    /api/m1/mqtt/connections     # MQTT 连接列表
POST   /api/m1/mqtt/connections     # 创建 MQTT 连接

GET    /api/m1/points/{point_id}/latest  # 获取点位最新值
```

**gRPC 接口（内部服务调用）**:
```protobuf
// api/m1/m1.proto
service M1Service {
  rpc GetAssetTree(GetAssetTreeRequest) returns (GetAssetTreeResponse);
  rpc CreateAsset(CreateAssetRequest) returns (CreateAssetResponse);
  rpc GetPointLatestValues(GetPointLatestValuesRequest) returns (GetPointLatestValuesResponse);
  rpc GetAssetRelationships(GetAssetRelationshipsRequest) returns (GetAssetRelationshipsResponse);
}
```

### M3 - 多模态数据管理

**职责**：
- 非结构化数据管理（文档、图像、向量）
- 文档上传、向量化、检索
- 统一数据查询接口（时序 + 文档 + 向量）

**技术栈**：
- Datalayers 多模态数据库
- S3/MinIO（文件存储）
- 向量数据库（RAG 检索）

### M4 - 工作流与规则引擎

**职责**：
- 实时事件检测（基于阈值、时间窗口）
- 复杂流式计算（CEP）
- 告警生成与触发
- 自定义算法（Python 脚本）

**技术栈**：
- EKuiper（流式 SQL 引擎）
- 规则配置（YAML/JSON）

### M5 - 数据分析与可视化

**职责**：
- 历史数据查询（SQL）
- 仪表板与数据探索
- 报表生成

### M6 - AI 运维智能体（未来）

**职责**：
- 智能根因分析（RCA）
- 多模态 RAG 查询
- 交互式专家辅助
- 诊断报告生成

**技术栈**（规划）：
- Python + LangChain
- 大语言模型（LLM）
- RAG（检索增强生成）

---

## 🚀 开发指南

### 环境搭建

#### 后端开发环境

**前置要求**:
- Go 1.23+
- Docker & Docker Compose
- PostgreSQL 14+
- protoc（生成 gRPC 代码）

**步骤**:
```bash
cd backend

# 1. 安装 Go 依赖
go mod download
go mod tidy

# 2. 生成 gRPC 代码（如需修改 proto）
make proto

# 3. 启动基础设施（PostgreSQL, Datalayers）
docker-compose -f deploy/docker-compose.yml up -d postgres datalayers

# 4. 配置服务（编辑 etc/*.yaml）
# 更新数据库连接、MQTT 连接等配置

# 5. 运行服务（多个终端）
make run-gateway   # Terminal 1: Gateway (Port 8888)
make run-m1        # Terminal 2: M1 Service (Port 50051)
make run-m3        # Terminal 3: M3 Service
```

**完全 Docker 化**:
```bash
make docker-build  # 构建镜像
make docker-up     # 启动所有服务
make docker-down   # 停止服务
```

#### 前端开发环境

**前置要求**:
- Node.js 16+
- npm 8+

**步骤**:
```bash
cd dashboard

# 1. 安装依赖
npm install

# 2. 启动开发服务器
npm run dev
# 访问 http://localhost:8080

# 3. 构建生产版本
npm run build

# 4. 预览生产构建
npm run preview
```

### 开发规范

#### 后端开发规范

**项目结构规范**:
- 遵循 Go 标准项目布局
- `cmd/`: 服务启动入口，保持简洁
- `internal/`: 业务逻辑，不对外暴露
- `pkg/`: 可复用的公共包

**命名规范**:
- 包名：小写，单数形式
- 文件名：小写 + 下划线（如 `asset_service.go`）
- 接口名：形容词 + er（如 `AssetManager`, `DataFetcher`）
- 结构体：PascalCase（如 `AssetNode`, `IotDataPoint`）

**API 设计规范**:
```go
// 统一响应格式
type Response struct {
    Code    int         `json:"code"`    // 0=成功，非0=失败
    Message string      `json:"message"`
    Data    interface{} `json:"data"`
    Timestamp int64     `json:"timestamp"`
}

// 错误码规范
const (
    CodeSuccess       = 0
    CodeParamError    = 1001  // 参数错误
    CodeNotFound      = 2001  // 资源不存在
    CodeUnauthorized  = 4001  // 未授权
    CodeInternalError = 5000  // 内部错误
)
```

**gRPC 服务间通信**:
- 所有服务间调用使用 gRPC（高性能）
- 使用 OpenTelemetry 进行分布式追踪
- 统一错误处理（gRPC Status Code）

**数据库规范**:
- 使用 GORM 进行数据访问
- 所有表必须有 `created_at` 和 `updated_at` 字段
- 使用 UUID 作为主键（ID 字段）
- 外键约束在应用层实现（避免数据库层级联删除）

**日志规范**:
```go
import "github.com/sirupsen/logrus"

// 使用结构化日志
logger.WithFields(logrus.Fields{
    "asset_id": assetID,
    "action": "create_device",
}).Info("Device created successfully")

// 错误日志
logger.WithError(err).Error("Failed to connect to database")
```

**并发规范**:
- MQTT 数据接入使用 Worker Pool 模式
- 避免无界 channel（设置合理容量）
- 使用 `context.Context` 控制 goroutine 生命周期
- 运行时缓存使用 `sync.Map` 或分段锁

#### 前端开发规范

**代码风格**:
- 使用 TypeScript 严格模式（`strict: true`）
- 组件命名：PascalCase（如 `AssetTree.vue`）
- 文件命名：PascalCase（Vue 组件）或 camelCase（TS/JS）
- 优先使用 Composition API + `<script setup>`

**组件开发**:
```vue
<script setup lang="ts">
// 必须定义 Props 和 Emits 类型
interface Props {
  assetId: string;
  readonly?: boolean;
}

interface Emits {
  (e: 'update', value: any): void;
  (e: 'delete', id: string): void;
}

const props = withDefaults(defineProps<Props>(), {
  readonly: false,
});

const emit = defineEmits<Emits>();

// 使用类型导入
import type { AssetNode } from '@/types/m1';
</script>
```

**API 调用规范**:
```typescript
// 统一使用封装的 axios 实例
import request from '@/api/request';

// API 接口定义
export const getAssetTree = (rootId?: string) => {
  return request.get<AssetNode[]>('/api/m1/assets/tree', {
    params: { rootId },
  });
};

// 组件中使用
import { getAssetTree } from '@/api/m1';

const loadTree = async () => {
  try {
    const data = await getAssetTree();
    // 处理数据
  } catch (error) {
    // 统一错误处理
    ElMessage.error('加载资产树失败');
  }
};
```

**国际化规范**:
```typescript
// src/i18n/locales/zh.ts
export default {
  m1: {
    asset: {
      title: '资产管理',
      createGroup: '创建组节点',
      createDevice: '创建设备',
    },
  },
};

// 组件中使用
<template>
  <h1>{{ $t('m1.asset.title') }}</h1>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n';
const { t } = useI18n();

const title = computed(() => t('m1.asset.title'));
</script>
```

**样式规范**:
```scss
// 使用 SCSS 变量和 CSS 变量
<style scoped lang="scss">
.asset-tree {
  padding: var(--padding-base);
  background-color: var(--bg-color-primary);
  
  &__header {
    font-size: 16px;
    font-weight: 600;
  }
  
  &__item {
    &:hover {
      background-color: var(--hover-bg-color);
    }
  }
}
</style>
```

---

## 📝 开发注意事项

### ⚠️ 当前状态（重要）

1. **业务逻辑未完全实现**：当前框架代码中的业务逻辑标记为 TODO，需根据 PRD 逐步实现
2. **数据库迁移**：需在 `dal/migrate.go` 中实现表结构的 AutoMigrate
3. **gRPC 代码生成**：修改 proto 后需执行 `make proto` 重新生成
4. **配置管理**：开发环境使用 `etc/*.yaml`，生产环境使用环境变量或配置中心

### 🔒 安全要求

1. **敏感信息**：
   - 密码、证书不以明文存储
   - 使用 bcrypt 加密密码（`pkg/password/`）
   - MQTT 密码使用 KMS 或配置中心管理

2. **JWT 认证**：
   - Token 有效期：24 小时
   - Refresh Token 有效期：7 天
   - Secret 通过环境变量配置

3. **CORS 配置**：
   - Gateway 配置 CORS 中间件
   - 生产环境限制允许的域名

### 📊 性能要求

1. **MQTT 数据接入**：
   - 支持 ≤1000 条 Topic 订阅
   - 消息吞吐量：数千条/秒
   - 延迟：< 100ms（P99）

2. **运行时缓存**：
   - 千级 QPS 支持
   - 并发安全（sync.Map 或分段锁）

3. **数据库查询**：
   - 资产树查询：< 200ms（万级节点）
   - 点位最新值查询：< 50ms（千级点位）

### 🐛 调试技巧

**后端调试**:
```bash
# 查看服务日志
docker-compose -f deploy/docker-compose.yml logs -f gateway

# 测试 gRPC 接口（使用 grpcurl）
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext -d '{"root_id":""}' localhost:50051 m1.M1Service/GetAssetTree

# 测试 HTTP 接口
curl -X GET http://localhost:8888/api/m1/assets/tree \
  -H "Authorization: Bearer {token}"
```

**前端调试**:
```bash
# 启用 Mock 模式（无需后端）
# 在 src/main.ts 中取消注释 mock 相关代码

# 查看 API 日志（已内置 apiLogger）
# 打开浏览器控制台查看 API 请求/响应日志
```

---

## 📚 关键文档参考

### PRD 文档（在 PRD/ 目录）
- `产品介绍.md`: 产品定位和核心价值
- `产品总体规划.md`: 产品路线图
- `M1-架构设计.md`: M1 模块详细架构设计 ⭐
- `M1-MQTT数据处理API文档.md`: M1 数据接入 API
- `M1-资产管理API文档.md`: M1 资产管理 API
- `M1-Datalayers存储设计.md`: M1 存储设计
- `Gateway架构设计.md`: Gateway 架构设计
- `前端技术栈规范.md`: 前端技术栈详细规范 ⭐

### 后端文档（在 backend/ 目录）
- `README.md`: 后端总体介绍
- `SETUP.md`: 开发环境配置
- `QUICKSTART.md`: 快速开始指南
- `DEBUG.md`: 调试指南

### 前端文档（在 dashboard/ 目录）
- `README.md`: 前端总体介绍
- `API_DOCUMENTATION.md`: API 文档
- `MOCK_GUIDE.md`: Mock 数据使用指南
- `DIALOG_USAGE.md`: 对话框使用指南
- `openapi-m1.yaml`: M1 OpenAPI 规范

---

## 🤖 Claude Code 开发建议

### 开发顺序建议

1. **阶段 1：数据模型与数据库设计**
   - 完善 PostgreSQL 表结构（`internal/m1/model/`）
   - 实现数据迁移（`internal/m1/dal/migrate.go`）
   - 编写单元测试

2. **阶段 2：M1 基础 API 实现**
   - 实现资产管理 API（CRUD）
   - 实现模板管理 API
   - 实现点位管理 API
   - Gateway 路由对接

3. **阶段 3：MQTT 数据接入**
   - 实现 MQTT 客户端连接
   - 实现 Topic 订阅与管理
   - 实现 Payload 解析与映射
   - 实现批量写入 Datalayers

4. **阶段 4：运行时缓存与查询**
   - 实现最新值缓存
   - 实现实时查询 API
   - 性能优化

5. **阶段 5：前端集成**
   - 实现资产树组件
   - 实现设备配置页面
   - 实现模板设计器
   - API 对接与测试

### 代码生成提示词模板

**当需要添加新的 API 端点时**:
```
请帮我在 M1 服务中添加一个获取资产详情的 API：
- HTTP 路径：GET /api/m1/assets/{id}
- 查询参数：include_children (bool, 可选) - 是否包含子节点
- 响应：AssetNode 对象（包含元数据、IoT 点位等）
- 需要实现：
  1. gRPC 接口定义（api/m1/m1.proto）
  2. gRPC 服务实现（internal/m1/logic/service.go）
  3. Gateway HTTP Handler（internal/gateway/handler/m1_handler.go）
  4. 路由注册（internal/gateway/router/router.go）
```

**当需要实现数据模型时**:
```
请帮我实现 M1 的资产节点数据模型：
- 参考：PRD/M1-架构设计.md 第 3.1 节
- 需要实现：
  1. GORM Model（internal/m1/model/asset_node.go）
  2. 数据库迁移（internal/m1/dal/migrate.go）
  3. Repository（internal/m1/dal/dal.go）
  4. TypeScript 类型（dashboard/src/types/m1.ts）
- 约束：
  - ID 使用 UUID
  - 支持树形结构（parent_id + path）
  - 元数据最多 10 个键值对
```

### 常见任务快速参考

**添加新的服务**:
1. 创建 `cmd/{service}/main.go`
2. 创建 `internal/{service}/server.go`
3. 创建 `api/{service}/{service}.proto`
4. 执行 `make proto`
5. 在 `deploy/docker-compose.yml` 添加服务配置
6. 在 Gateway 添加 gRPC 客户端

**添加新的 HTTP 端点**:
1. 在 `internal/gateway/handler/` 添加处理器方法
2. 在 `internal/gateway/router/router.go` 注册路由
3. 调用对应微服务的 gRPC 方法
4. 更新 API 文档（openapi-*.yaml）

**添加新的前端页面**:
1. 在 `dashboard/src/views/` 创建页面组件
2. 在 `dashboard/src/router/index.ts` 注册路由
3. 在 `dashboard/src/api/` 添加 API 接口
4. 在 `dashboard/src/i18n/locales/` 添加国际化文本

---

## 🎯 总结

本项目是一个**企业级、微服务架构、AI 原生**的工业数据运营平台。核心技术栈：

- **后端**：Go + Gin + gRPC + GORM + PostgreSQL + Datalayers + MQTT
- **前端**：Vue 3 + TypeScript + Element Plus + Vite

核心模块：
- **M1（UNS Engine）**：资产建模 + MQTT 数据接入 + 运行时缓存
- **M3**：多模态数据管理
- **M4**：工作流与规则引擎
- **M5**：数据分析与可视化
- **M6**（未来）：AI 运维智能体

开发时请：
1. ✅ 遵循项目结构和命名规范
2. ✅ 参考 PRD 文档中的详细设计
3. ✅ 使用 TypeScript 严格模式
4. ✅ 编写单元测试
5. ✅ 添加日志和错误处理
6. ✅ 注重性能和并发安全

**下一步行动**：从 M1 模块的数据模型和基础 API 开始实现，逐步完善整个平台。

---

📌 **本文档会随项目演进持续更新**。如有疑问，请参考 PRD/ 目录下的详细设计文档。
