# 快速启动指南

## 项目概述

这是一个基于 **Vue 3 + TypeScript + Element Plus** 的企业级工业数据运维平台前端项目，包含完整的布局系统和 M1 工业数据建模模块。

## 安装步骤

### 1. 安装依赖

```bash
cd dashboard
npm install
```



### 2. 启动开发服务器

```bash
npm run dev
```

访问 `http://localhost:8080` 即可看到应用。

### 3. 构建生产版本

```bash
npm run build
```

构建产物将生成在 `dist/` 目录。

## 项目特性

### ✅ 已完成功能

#### 整体布局
- ✅ 深色主题顶部导航栏（仿 EMQX 风格）
- ✅ 侧边栏导航菜单（多级菜单支持）
- ✅ 响应式布局系统
- ✅ 用户信息和工具栏
- ✅ 搜索功能

#### M1 工业数据建模模块
- ✅ 资产模型视图
  - 层级化资产树展示
  - 组节点和设备节点管理
  - 右键上下文菜单（创建、重命名、删除）
  - 搜索过滤功能
  
- ✅ 设备模板视图
  - 模板列表展示
  - 模板设计器
  - 模板参数配置
  - 参数化模板实例化

- ✅ 配置面板
  - 组节点配置（常规、元数据）
  - 设备节点配置（常规、元数据、IoT 数据、知识库关联）
  - 模板设计器（常规、模板参数、元数据、IoT 数据）

- ✅ IoT 数据管理
  - 测量数据配置（MQTT Topic 映射）
  - 计算数据 - 公式
  - 计算数据 - 时间窗口聚合
  - 支持多种数据类型

- ✅ 知识库标签关联

## 核心约束（已修复）

### ⚠️ 重要：树形结构约束

根据 M1-工业数据建模.md 的名词定义：

1. **组节点 (Group Node)**: 可包含组节点或设备节点
2. **设备节点 (Device Node)**: 不可再包含子节点

**实现**：
- ✅ 根节点只能添加组节点
- ✅ 设备节点只能添加在组节点下
- ✅ 设备节点不能包含子节点
- ✅ 右键菜单根据节点类型显示不同操作

## 技术栈

严格按照 `前端技术栈规范.md` 的要求：

| 技术 | 版本 | 说明 |
|------|------|------|
| Vue | 3.2.37 | 核心框架 |
| TypeScript | ~4.1.5 | 编程语言 |
| Element Plus | ^2.5.3 | UI 组件库 |
| Vue Router | ^4.0.16 | 路由管理 |
| Vuex | ^4.0.16 | 状态管理 |
| Vue I18n | 9.1.4 | 国际化 |
| Axios | ^0.24.0 | HTTP 客户端 |
| Vite | ^4.0.0 | 构建工具 |
| SCSS | ^1.42.1 | CSS 预处理器 |

## 项目结构

```
dashboard/
├── src/
│   ├── views/
│   │   ├── layout/           # 主布局
│   │   │   ├── Index.vue     # 布局容器
│   │   │   └── components/
│   │   │       ├── Header.vue     # 顶部导航栏
│   │   │       └── Sidebar.vue    # 侧边栏
│   │   ├── m1/               # M1 模块
│   │   │   ├── Index.vue     # M1 主入口
│   │   │   ├── components/   # M1 组件
│   │   │   └── data/         # 示例数据
│   │   ├── monitoring/       # 监控页面（占位）
│   │   ├── access-control/   # 访问控制（占位）
│   │   └── integration/      # 集成页面（占位）
│   ├── types/                # TypeScript 类型
│   ├── router/               # 路由配置
│   ├── store/                # Vuex 状态
│   ├── i18n/                 # 国际化
│   └── styles/               # 全局样式
├── package.json
├── vite.config.ts
├── tsconfig.json
└── README.md
```

## M1 模块使用说明

### 资产树操作

1. **添加组节点**
   - 点击工具栏的 ➕ 按钮，或
   - 右键组节点 → "创建子组"

2. **添加设备**
   - 右键组节点 → "创建设备"（直接创建）
   - 右键组节点 → "从模板创建设备"（从模板实例化）

3. **编辑节点**
   - 左键点击节点，在右侧配置面板中编辑
   - 右键节点 → "重命名"

4. **删除节点**
   - 右键节点 → "删除"

### 模板操作

1. **创建模板**
   - 切换到"模板"视图
   - 点击工具栏的 ➕ 按钮

2. **编辑模板**
   - 点击模板项，在右侧设计器中编辑
   - 配置模板参数、元数据、IoT 数据

3. **使用模板**
   - 在资产树中，右键组节点 → "从模板创建设备"
   - 输入参数值，系统自动替换 `${参数名}`

### IoT 数据配置

支持三种类型：

1. **测量数据**：从 MQTT Topic 映射
   - 配置 Topic: `factory/z1/device-001/temp`
   - 支持 JSON Path: `value.temp`

2. **计算数据 - 公式**：
   - 公式: `([Temperature] * 1.8) + 32`

3. **计算数据 - 时间窗口**：
   - 源数据点: Temperature
   - 聚合函数: AVG, MIN, MAX, SUM, COUNT
   - 时间窗口: 5m, 1h, 1d

## 开发建议

### 1. 代码风格
- 使用 `<script setup>` 语法
- 严格使用 TypeScript 类型
- Props 和 Emits 定义类型

### 2. 组件开发
```vue
<script setup lang="ts">
import type { PropType } from 'vue';

interface Props {
  data: SomeType;
}

const props = defineProps<Props>();
const emit = defineEmits<{
  change: [value: string];
}>();
</script>
```

### 3. 国际化
```typescript
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const title = t('m1.title');
```

## 下一步开发

### 待实现功能
- [ ] API 接口集成
- [ ] 数据持久化（LocalStorage/后端）
- [ ] 完善删除节点逻辑（级联删除）
- [ ] 模板实例化参数输入对话框优化
- [ ] 拖拽排序资产树
- [ ] 批量导入/导出
- [ ] 权限管理
- [ ] 监控、访问控制、集成等其他模块

### 性能优化
- [ ] 虚拟滚动（大数据量资产树）
- [ ] 懒加载路由
- [ ] 组件按需加载

## 常见问题

### Q: 启动报错？
A: 确保 Node.js 版本 >= 16，运行 `npm install` 安装所有依赖。

### Q: 为什么根节点不能直接添加设备？
A: 根据 M1 模块的名词定义，设备节点必须在组节点下，不能直接在根节点下添加。

### Q: 如何切换语言？
A: 当前支持中英文，可在 Header 组件中添加语言切换按钮，调用 `i18n.global.locale.value = 'en'`。

### Q: 如何对接后端 API？
A: 在 `src/api/` 目录下创建 API 模块，使用 Axios 统一请求。参考：
```typescript
// src/api/m1.ts
import axios from 'axios';
import type { AssetNode } from '@/types/m1';

export const getAssets = () => axios.get<AssetNode[]>('/api/m1/assets');
export const saveAsset = (data: AssetNode) => axios.post('/api/m1/assets', data);
```

## 联系方式

如有问题，请联系项目负责人。

