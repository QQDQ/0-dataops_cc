# API 接口文档

本文档描述了前端项目中定义的所有 API 接口。当前使用 Mock 服务模拟后端数据，后端开发完成后可以直接替换为真实的后端接口。

## 目录

- [API 基础配置](#api-基础配置)
- [M1 工业数据建模模块](#m1-工业数据建模模块)
- [认证模块](#认证模块)
- [监控模块](#监控模块)
- [访问控制模块](#访问控制模块)
- [集成模块](#集成模块)
- [Mock 服务配置](#mock-服务配置)

## API 基础配置

### 统一响应格式

所有 API 响应都遵循以下格式：

```typescript
interface ApiResponse<T> {
  code: number;      // 状态码，200 表示成功
  message: string;   // 响应消息
  data: T;          // 响应数据
  timestamp?: number; // 时间戳
}
```

### 分页响应格式

```typescript
interface PaginatedResponse<T> {
  items: T[];        // 数据列表
  total: number;     // 总数量
  page: number;      // 当前页码
  pageSize: number;  // 每页数量
}
```

### 请求配置

- **Base URL**: `/api` (可通过环境变量 `VITE_API_BASE_URL` 配置)
- **请求头**: `Content-Type: application/json`
- **认证**: Bearer Token (从 localStorage 的 `token` 字段读取)

## M1 工业数据建模模块

### 资产相关 API

#### 获取资产树
```
GET /api/m1/assets
```

**响应**: `AssetNode[]`

#### 获取单个资产节点
```
GET /api/m1/assets/:id
```

**参数**:
- `id` (path): 资产节点 ID

**响应**: `AssetNode`

#### 创建组节点
```
POST /api/m1/assets/groups
```

**请求体**:
```typescript
{
  name: string;
  metadata?: Record<string, string>;
  parentId?: string;  // 可选，指定父节点 ID
}
```

**响应**: `GroupNode`

#### 创建设备节点
```
POST /api/m1/assets/devices
```

**请求体**:
```typescript
{
  name: string;
  parentId: string;      // 必需，父节点 ID
  templateId?: string;   // 可选，模板 ID
  metadata?: Record<string, string>;
  iotData?: IotDataPoint[];
  kbTags?: string[];
}
```

**响应**: `DeviceNode`

#### 更新资产节点
```
PUT /api/m1/assets/:id
```

**请求体**: `Partial<AssetNode>`

**响应**: `AssetNode`

#### 删除资产节点
```
DELETE /api/m1/assets/:id
```

**响应**: `void`

#### 移动资产节点
```
POST /api/m1/assets/:id/move
```

**请求体**:
```typescript
{
  targetParentId: string;
}
```

**响应**: `void`

### 模板相关 API

#### 获取模板列表
```
GET /api/m1/templates
```

**查询参数**:
- `page?: number` - 页码，默认 1
- `pageSize?: number` - 每页数量，默认 10
- `keyword?: string` - 搜索关键词

**响应**: `PaginatedResponse<DeviceTemplate>`

#### 获取单个模板
```
GET /api/m1/templates/:id
```

**响应**: `DeviceTemplate`

#### 创建模板
```
POST /api/m1/templates
```

**请求体**: `Partial<DeviceTemplate>`

**响应**: `DeviceTemplate`

#### 更新模板
```
PUT /api/m1/templates/:id
```

**请求体**: `Partial<DeviceTemplate>`

**响应**: `DeviceTemplate`

#### 删除模板
```
DELETE /api/m1/templates/:id
```

**响应**: `void`

#### 从模板创建设备
```
POST /api/m1/templates/:id/create-device
```

**请求体**:
```typescript
{
  parentId: string;
  params: Record<string, string>;  // 模板参数值
}
```

**响应**: `DeviceNode`

### 验证 API

#### 验证 IoT 数据点映射
```
POST /api/m1/validate/mapping
```

**请求体**:
```typescript
{
  mapping: string;
}
```

**响应**:
```typescript
{
  valid: boolean;
  message?: string;
}
```

## 认证模块

### 用户登录
```
POST /api/auth/login
```

**请求体**:
```typescript
{
  username: string;
  password: string;
}
```

**响应**:
```typescript
{
  token: string;
  user: UserInfo;
  expiresIn: number;
}
```

### 用户登出
```
POST /api/auth/logout
```

**响应**: `void`

### 获取当前用户信息
```
GET /api/auth/me
```

**响应**: `UserInfo`

### 刷新 Token
```
POST /api/auth/refresh
```

**响应**:
```typescript
{
  token: string;
  expiresIn: number;
}
```

### 修改密码
```
POST /api/auth/change-password
```

**请求体**:
```typescript
{
  oldPassword: string;
  newPassword: string;
}
```

**响应**: `void`

## 监控模块

### 获取监控指标数据
```
GET /api/monitoring/metrics
```

**查询参数**:
- `deviceId?: string` - 设备 ID
- `metricNames?: string[]` - 指标名称列表
- `startTime: number` - 开始时间（时间戳）
- `endTime: number` - 结束时间（时间戳）
- `interval?: string` - 时间间隔

**响应**: `MetricData[]`

### 获取设备状态列表
```
GET /api/monitoring/devices/status
```

**查询参数**: `QueryParams` (分页、排序、搜索)

**响应**: `PaginatedResponse<DeviceStatus>`

### 获取告警列表
```
GET /api/monitoring/alerts
```

**查询参数**:
- `page?: number`
- `pageSize?: number`
- `keyword?: string`
- `level?: 'info' | 'warning' | 'error' | 'critical'`
- `status?: 'active' | 'resolved'`

**响应**: `PaginatedResponse<Alert>`

### 确认告警
```
POST /api/monitoring/alerts/:id/acknowledge
```

**响应**: `void`

### 解决告警
```
POST /api/monitoring/alerts/:id/resolve
```

**响应**: `void`

## 访问控制模块

### 用户管理

#### 获取用户列表
```
GET /api/access-control/users
```

**查询参数**: `QueryParams`

**响应**: `PaginatedResponse<User>`

#### 创建用户
```
POST /api/access-control/users
```

**请求体**:
```typescript
{
  username: string;
  password: string;
  email?: string;
  avatar?: string;
  roles?: string[];
}
```

**响应**: `User`

#### 更新用户
```
PUT /api/access-control/users/:id
```

**请求体**: `Partial<User>`

**响应**: `User`

#### 删除用户
```
DELETE /api/access-control/users/:id
```

**响应**: `void`

#### 重置用户密码
```
POST /api/access-control/users/:id/reset-password
```

**请求体**:
```typescript
{
  newPassword: string;
}
```

**响应**: `void`

### 角色管理

#### 获取角色列表
```
GET /api/access-control/roles
```

**查询参数**: `QueryParams`

**响应**: `PaginatedResponse<Role>`

#### 创建角色
```
POST /api/access-control/roles
```

**请求体**:
```typescript
{
  name: string;
  description?: string;
  permissions: string[];
}
```

**响应**: `Role`

#### 更新角色
```
PUT /api/access-control/roles/:id
```

**请求体**: `Partial<Role>`

**响应**: `Role`

#### 删除角色
```
DELETE /api/access-control/roles/:id
```

**响应**: `void`

### 权限管理

#### 获取权限列表
```
GET /api/access-control/permissions
```

**响应**: `Permission[]`

## 集成模块

### 数据源管理

#### 获取数据源列表
```
GET /api/integration/data-sources
```

**查询参数**: `QueryParams`

**响应**: `PaginatedResponse<DataSource>`

#### 创建数据源
```
POST /api/integration/data-sources
```

**请求体**:
```typescript
{
  name: string;
  type: 'mqtt' | 'http' | 'database' | 'file' | 'kafka' | 'other';
  config: Record<string, any>;
}
```

**响应**: `DataSource`

#### 更新数据源
```
PUT /api/integration/data-sources/:id
```

**请求体**: `Partial<DataSource>`

**响应**: `DataSource`

#### 删除数据源
```
DELETE /api/integration/data-sources/:id
```

**响应**: `void`

#### 测试数据源连接
```
POST /api/integration/data-sources/:id/test
```

**响应**:
```typescript
{
  success: boolean;
  message?: string;
}
```

### 数据转换规则

#### 获取转换规则列表
```
GET /api/integration/transform-rules
```

**查询参数**: `QueryParams`

**响应**: `PaginatedResponse<TransformRule>`

#### 创建转换规则
```
POST /api/integration/transform-rules
```

**请求体**:
```typescript
{
  name: string;
  sourceId: string;
  targetId?: string;
  script: string;
  enabled?: boolean;
}
```

**响应**: `TransformRule`

#### 更新转换规则
```
PUT /api/integration/transform-rules/:id
```

**请求体**: `Partial<TransformRule>`

**响应**: `TransformRule`

#### 删除转换规则
```
DELETE /api/integration/transform-rules/:id
```

**响应**: `void`

### 数据流管理

#### 获取数据流列表
```
GET /api/integration/data-flows
```

**查询参数**: `QueryParams`

**响应**: `PaginatedResponse<DataFlow>`

#### 创建数据流
```
POST /api/integration/data-flows
```

**请求体**:
```typescript
{
  name: string;
  description?: string;
  sourceId: string;
  targetId?: string;
  transformRules?: string[];
}
```

**响应**: `DataFlow`

#### 更新数据流
```
PUT /api/integration/data-flows/:id
```

**请求体**: `Partial<DataFlow>`

**响应**: `DataFlow`

#### 删除数据流
```
DELETE /api/integration/data-flows/:id
```

**响应**: `void`

#### 启动数据流
```
POST /api/integration/data-flows/:id/start
```

**响应**: `void`

#### 停止数据流
```
POST /api/integration/data-flows/:id/stop
```

**响应**: `void`

## Mock 服务配置

### 启用/禁用 Mock

Mock 服务默认在开发环境自动启用。可以通过环境变量控制：

- **开发环境**: 默认启用（`import.meta.env.DEV === true`）
- **生产环境**: 默认禁用
- **手动控制**: 设置 `VITE_ENABLE_MOCK=true` 强制启用，`VITE_ENABLE_MOCK=false` 强制禁用

### Mock 数据存储

Mock 服务使用内存存储模拟数据库：
- 数据在页面刷新后会重置
- 不同模块的数据相互独立
- 支持 CRUD 操作

### Mock 延迟

Mock 请求会模拟网络延迟（200-500ms），以更真实地模拟后端响应。

### 切换真实后端

当后端开发完成后，只需要：

1. 设置环境变量 `VITE_ENABLE_MOCK=false` 禁用 Mock
2. 配置 `VITE_API_BASE_URL` 指向真实后端地址
3. 确保后端接口遵循本文档定义的 API 规范

## 使用示例

### 在组件中使用 API

```typescript
import * as m1Api from '@/api/m1';
import { ElMessage } from 'element-plus';

// 获取资产树
const loadAssets = async () => {
  try {
    const assets = await m1Api.getAssets();
    console.log('资产列表:', assets);
  } catch (error: any) {
    ElMessage.error('加载失败: ' + error.message);
  }
};

// 创建组节点
const createGroup = async () => {
  try {
    const newGroup = await m1Api.createGroup({
      name: '新组',
      metadata: {},
    });
    ElMessage.success('创建成功');
  } catch (error: any) {
    ElMessage.error('创建失败: ' + error.message);
  }
};
```

## 注意事项

1. 所有 API 请求都会自动添加 Bearer Token（如果存在）
2. 响应拦截器会自动处理错误并显示错误消息
3. Mock 服务仅在开发环境或明确启用时才会工作
4. 生产环境请确保禁用 Mock 服务并配置真实后端地址

