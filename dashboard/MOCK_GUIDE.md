# Mock 服务使用指南

## 概述

本项目已配置完整的 Mock 服务，可以在没有后端的情况下完整运行前端应用。Mock 服务会自动拦截所有 API 请求并返回模拟数据。

## 快速开始

### 1. 启动开发服务器

```bash
cd dashboard
npm install
npm run dev
```

Mock 服务会在开发环境自动启用，你可以在浏览器控制台看到 `[Mock] Mock 服务已启用` 的提示。

### 2. 使用 API

在组件中直接使用 API 接口，无需任何额外配置：

```typescript
import * as m1Api from '@/api/m1';

// 获取资产树
const assets = await m1Api.getAssets();

// 创建组节点
const newGroup = await m1Api.createGroup({
  name: '新组',
  metadata: {},
});
```

## Mock 服务配置

### 启用/禁用 Mock

**开发环境**（默认启用）:
- Mock 服务会自动启用
- 无需任何配置

**生产环境**（默认禁用）:
- Mock 服务默认禁用
- 如需启用，设置环境变量 `VITE_ENABLE_MOCK=true`

**手动控制**:
- 创建 `.env` 文件（或 `.env.local`）
- 添加 `VITE_ENABLE_MOCK=true` 启用
- 添加 `VITE_ENABLE_MOCK=false` 禁用

### 配置后端地址

当后端开发完成后，配置真实后端地址：

```bash
# .env.production
VITE_API_BASE_URL=https://api.example.com
VITE_ENABLE_MOCK=false
```

## Mock 数据说明

### 数据存储

- Mock 数据存储在内存中
- 页面刷新后数据会重置
- 支持完整的 CRUD 操作

### 初始数据

Mock 服务会使用 `src/views/m1/data/sampleData.ts` 中的示例数据作为初始数据。

### 模拟延迟

Mock 请求会模拟 200-500ms 的网络延迟，以更真实地模拟后端响应。

## 已实现的 API 模块

### ✅ M1 工业数据建模模块
- 资产树管理（CRUD）
- 设备模板管理（CRUD）
- 从模板创建设备
- 数据验证

### ✅ 认证模块
- 用户登录/登出
- 获取当前用户信息
- Token 刷新
- 修改密码

### ✅ 监控模块
- 获取监控指标
- 设备状态查询
- 告警管理

### ✅ 访问控制模块
- 用户管理（CRUD）
- 角色管理（CRUD）
- 权限查询

### ✅ 集成模块
- 数据源管理（CRUD）
- 数据转换规则（CRUD）
- 数据流管理（CRUD）
- 数据流启动/停止

## 测试账号

Mock 服务提供了以下测试账号：

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin  | admin123 | admin |
| user   | user123   | user  |

## 切换真实后端

当后端开发完成后，按以下步骤切换：

1. **禁用 Mock 服务**
   ```bash
   # .env.production
   VITE_ENABLE_MOCK=false
   ```

2. **配置后端地址**
   ```bash
   # .env.production
   VITE_API_BASE_URL=https://your-backend-api.com
   ```

3. **确保后端接口规范**
   - 后端接口需要遵循 `API_DOCUMENTATION.md` 中定义的规范
   - 响应格式必须符合 `ApiResponse<T>` 格式

4. **测试接口**
   - 确保所有 API 接口正常工作
   - 检查认证、错误处理等

## 常见问题

### Q: Mock 数据在哪里修改？

A: Mock 数据在各个模块的 mock 文件中：
- `src/mock/m1.ts` - M1 模块数据
- `src/mock/auth.ts` - 认证模块数据
- `src/mock/monitoring.ts` - 监控模块数据
- `src/mock/access-control.ts` - 访问控制模块数据
- `src/mock/integration.ts` - 集成模块数据

### Q: 如何添加新的 API 接口？

A: 
1. 在 `src/api/` 目录下添加接口定义
2. 在对应的 `src/mock/` 文件中实现 Mock 处理逻辑
3. 更新 `API_DOCUMENTATION.md` 文档

### Q: Mock 请求失败怎么办？

A: 
1. 检查浏览器控制台是否有错误信息
2. 确认 Mock 服务已启用（查看控制台日志）
3. 检查 API 路径是否正确
4. 查看 `src/mock/index.ts` 中的路由匹配逻辑

### Q: 如何调试 Mock 数据？

A: 
1. 在浏览器控制台查看网络请求
2. 在 Mock 处理函数中添加 `console.log` 输出
3. 使用 Vue DevTools 查看组件状态

## 更多信息

- 详细的 API 接口文档请查看 `API_DOCUMENTATION.md`
- 项目结构说明请查看 `README.md`

