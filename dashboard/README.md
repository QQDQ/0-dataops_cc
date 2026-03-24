# EMQX Industrial DataOps Platform

基于 Vue 3 + TypeScript + Element Plus 的工业数据运维平台前端项目。

## 技术栈

- **框架**: Vue 3.2.37 (Composition API + `<script setup>`)
- **语言**: TypeScript 4.1.5 (严格模式)
- **构建工具**: Vite 4.0
- **UI 组件库**: Element Plus 2.5.3
- **路由**: Vue Router 4.0.16
- **状态管理**: Vuex 4.0.16
- **国际化**: Vue I18n 9.1.4
- **HTTP 客户端**: Axios 0.24.0
- **样式**: SCSS/Sass 1.42.1

## 项目结构

```
dashboard/
├── src/
│   ├── api/              # API 接口定义
│   ├── assets/          # 静态资源
│   ├── components/      # 公共组件
│   ├── i18n/            # 国际化
│   │   ├── index.ts
│   │   └── locales/
│   │       ├── zh.ts
│   │       └── en.ts
│   ├── router/          # 路由配置
│   │   └── index.ts
│   ├── store/           # Vuex 状态管理
│   │   └── index.ts
│   ├── styles/          # 全局样式
│   │   ├── index.scss
│   │   └── variables.scss
│   ├── types/           # TypeScript 类型定义
│   │   └── m1.ts        # M1 模块类型
│   ├── views/           # 页面组件
│   │   ├── layout/      # 主布局
│   │   │   ├── Index.vue
│   │   │   └── components/
│   │   │       ├── Header.vue
│   │   │       └── Sidebar.vue
│   │   ├── m1/          # M1 工业数据建模模块
│   │   │   ├── Index.vue
│   │   │   ├── components/
│   │   │   │   ├── WelcomePage.vue
│   │   │   │   ├── M1Sidebar.vue
│   │   │   │   ├── GroupConfig.vue
│   │   │   │   ├── DeviceConfig.vue
│   │   │   │   └── TemplateDesigner.vue
│   │   │   └── data/
│   │   │       └── sampleData.ts
│   │   ├── monitoring/  # 监控页面
│   │   ├── access-control/  # 访问控制页面
│   │   └── integration/     # 集成页面
│   ├── App.vue
│   └── main.ts
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts
└── README.md
```

## 快速开始

### 安装依赖

```bash
npm install
```

### 启动开发服务器

```bash
npm run dev
```

项目将在 `http://localhost:8080` 启动。

### 构建生产版本

```bash
npm run build
```

### 预览生产构建

```bash
npm run preview
```

## M1 工业数据建模模块

M1 模块是本项目的核心功能模块，提供工业资产建模和数据映射能力。

### 主要功能

#### 1. 资产模型管理
- **资产树**: 支持层级化的资产组织结构
- **组节点**: 用于组织层级（如工厂、车间、区域）
- **设备节点**: 代表物理或逻辑设备单元
- **元数据管理**: 为节点添加键值对元数据
- **右键菜单**: 支持创建子组、创建设备、重命名、删除等操作

#### 2. 设备模板
- **模板设计器**: 创建可复用的设备模板
- **模板参数**: 使用 `${参数名}` 语法实现参数化
- **模板实例化**: 从模板快速创建设备实例
- **参数替换**: 实例化时自动替换参数值

#### 3. IoT 数据配置
- **测量数据**: 从 MQTT Topic 映射的实时数据
- **计算数据 - 公式**: 基于公式计算的派生数据
- **计算数据 - 时间窗口**: 基于时间窗口聚合的数据
- **数据类型支持**: Integer, Double, Boolean, String, Struct

#### 4. 知识库关联
- **标签系统**: 为设备关联知识库标签
- **AI 上下文**: 为 AI 智能体提供上下文信息

### 数据结构

详见 `src/types/m1.ts`:

- `AssetNode`: 资产节点（组节点或设备节点）
- `GroupNode`: 组节点
- `DeviceNode`: 设备节点
- `DeviceTemplate`: 设备模板
- `IotDataPoint`: IoT 数据点

### 核心约束

1. **树形结构约束**: 
   - 根节点只能添加组节点
   - 设备节点只能添加在组节点下
   - 设备节点不能包含子节点

2. **模板设备约束**:
   - 来自模板的设备 IoT 数据为只读
   - 需要修改时，应编辑对应模板

## 开发规范

### 代码风格
- 使用 TypeScript 严格模式
- 组件命名：PascalCase
- 优先使用 Composition API 和 `<script setup>`
- 使用类型导入：`import type { ... }`

### 组件开发
- Props 和 Emits 必须定义类型
- 统一使用 Element Plus 组件库
- 组件化开发，提高复用性

### 国际化
- 所有用户可见文本使用 i18n
- 支持中英文切换

### 样式规范
- 使用 SCSS 预处理器
- 使用 CSS 变量定义主题色
- 响应式设计

## 浏览器兼容性

支持现代浏览器（Chrome、Firefox、Safari、Edge 最新版本）。

## License

Private

