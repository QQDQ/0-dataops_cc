# M1 资产管理 API 文档

> 版本：v1.2  
> 最后更新：2026-02-13

## 概述

本文档描述 M1 模块（工业数据建模）的资产管理 API 接口。所有接口统一返回格式：
- **成功响应**：`{ data: {...} }`（没有 `error` 字段）
- **失败响应**：`{ error: 错误码, message: "错误消息" }`

## 基础路径

所有接口的基础路径：`/api/v1/m1`

**完整 URL 示例**：`GET /api/v1/m1/assets`、`POST /api/v1/m1/assets/devices`

## 1. 资产管理接口

### 1.1 获取资产树

**接口**：`GET /assets`

**描述**：获取完整的资产树结构，返回所有根节点及其子节点（组节点和设备节点）。

**请求参数**：无

**响应示例**：
```json
{
  "data": [
    {
      "id": "group-001",
      "type": "group",
      "name": "工厂A",
      "alias": "工厂A别名",
      "namespace": "工厂A",
      "description": "工厂A的描述",
      "metadata": {
        "location": "Building A",
        "zone": "North"
      },
      "createdAt": 1707568800000,
      "updatedAt": 1707568800000,
      "children": [
        {
          "id": "device-001",
          "type": "device",
          "name": "设备001",
          "alias": "设备001别名",
          "namespace": "工厂A/设备001",
          "description": "设备描述",
          "source": "direct",
          "metadata": {
            "model": "ABC-100"
          },
          "iotData": [
            {
              "name": "temp",
              "type": "measurement",
              "dataType": "Double",
              "mapping": "factory/device001/temp",
              "jsonPath": "$.temp"
            }
          ],
          "kbTags": [],
          "createdAt": 1707568800000,
          "updatedAt": 1707568800000,
          "children": []
        }
      ]
    }
  ]
}
```

**响应字段说明**：
| 字段 | 类型 | 说明 |
|------|------|------|
| `namespace` | string | 节点命名空间路径，如 `工厂A/设备001`（用于 UNS 和 MQTT Topic） |
| `alias` | string | 节点别名，支持中文，可用于展示 |
| `createdAt` | number | 创建时间戳（毫秒） |
| `updatedAt` | number | 更新时间戳（毫秒） |

### 1.2 获取单个节点

**接口**：`GET /assets/:id`

**描述**：根据 ID 获取单个节点（组节点或设备节点）。

**路径参数**：
- `id` (string, required): 节点 ID

**响应示例**（组节点）：
```json
{
  "data": {
    "id": "group-001",
    "type": "group",
    "name": "工厂A",
    "alias": "工厂A别名",
    "namespace": "工厂A",
    "description": "工厂A的描述",
    "metadata": {},
    "createdAt": 1707568800000,
    "updatedAt": 1707568800000,
    "children": [...]
  }
}
```

**响应示例**（设备节点）：
```json
{
  "data": {
    "id": "device-001",
    "type": "device",
    "name": "设备001",
    "alias": "设备001别名",
    "namespace": "工厂A/设备001",
    "description": "设备描述",
    "source": "direct",
    "metadata": {},
    "iotData": [...],
    "kbTags": [],
    "createdAt": 1707568800000,
    "updatedAt": 1707568800000,
    "children": []
  }
}
```

### 1.3 创建组节点

**接口**：`POST /assets/groups`

**描述**：创建新的组节点。

**请求体**：
```json
{
  "name": "工厂A",
  "alias": "工厂A别名",
  "description": "工厂A的描述",
  "metadata": {
    "location": "Building A"
  },
  "parentId": null
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 节点名称 |
| alias | string | 否 | 别名，支持中文 |
| description | string | 否 | 描述 |
| metadata | object | 否 | 元数据键值对 |
| parentId | string \| null | 否 | 父节点 ID，null 或省略表示根节点 |

**响应示例**：
```json
{
  "data": {
    "id": "group-001",
    "type": "group",
    "name": "工厂A",
    "alias": "工厂A别名",
    "namespace": "工厂A",
    "description": "工厂A的描述",
    "metadata": {
      "location": "Building A"
    },
    "createdAt": 1707568800000,
    "updatedAt": 1707568800000,
    "children": []
  }
}
```

### 1.4 创建设备节点

**接口**：`POST /assets/devices`

**描述**：创建新的设备节点。

**请求体**：
```json
{
  "name": "设备001",
  "alias": "设备001别名",
  "description": "设备描述",
  "metadata": {
    "model": "ABC-100"
  },
  "parentId": "group-001",
  "templateId": null,
  "iotData": [
    {
      "name": "temp",
      "type": "measurement",
      "dataType": "Double",
      "mapping": "factory/device001/temp",
      "jsonPath": "$.temp",
      "description": "温度传感器"
    }
  ],
  "kbTags": []
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 节点名称 |
| alias | string | 否 | 别名，支持中文 |
| parentId | string | 是 | 父组节点 ID |
| templateId | string | 否 | 模板 ID，从模板创建设备时传入 |
| iotData | array | 否 | IoT 数据点列表 |
| kbTags | array | 否 | 知识库关联标签（用于关联 M3 知识库文档） |

**iotData 单项说明**：
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 点位名称（如 temp、humidity） |
| type | string | 是 | 点位类型：measurement / computed-formula / computed-window |
| dataType | string | 是 | 数据类型：Boolean / Integer / Double / String |
| mapping | string | 是 | MQTT Topic（如 factory/device001/temp） |
| jsonPath | string | 否 | JSON 路径，用于从 MQTT Payload 提取值，**必须以 `$` 开头**（如 `$.temp`） |
| description | string | 否 | 点位描述 |

**响应示例**：
```json
{
  "data": {
    "id": "device-001",
    "type": "device",
    "name": "设备001",
    "alias": "设备001别名",
    "namespace": "工厂A/设备001",
    "description": "设备描述",
    "source": "direct",
    "metadata": {
      "model": "ABC-100"
    },
    "iotData": [...],
    "kbTags": [],
    "createdAt": 1707568800000,
    "updatedAt": 1707568800000,
    "children": []
  }
}
```

### 1.5 更新节点

**接口**：`PUT /assets/:id`

**描述**：更新节点（组节点或设备节点）的基本信息、元数据等。

**路径参数**：
- `id` (string, required): 节点 ID

**请求体**：
```json
{
  "name": "新名称",
  "alias": "新别名",
  "description": "新描述",
  "metadata": {
    "key": "value"
  },
  "iotData": [...],
  "kbTags": []
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 否 | 新名称 |
| alias | string | 否 | 新别名 |
| description | string | 否 | 新描述 |
| metadata | object | 否 | 元数据（完整覆盖） |
| iotData | array | 否 | IoT 数据点（仅设备节点，完整覆盖） |
| kbTags | array | 否 | 知识库关联标签（仅设备节点，用于关联 M3 知识库文档） |

**部分更新说明**：本接口支持部分更新。请求体中仅需包含要更新的字段，未传字段保持不变。设备节点信息页上的「编辑元数据」「编辑 IoT 数据」「编辑知识库关联」可分别只传 `metadata`、`iotData`、`kbTags` 进行单块更新。

**响应示例**：
```json
{
  "data": {
    "id": "device-001",
    "type": "device",
    "name": "新名称",
    "alias": "新别名",
    "namespace": "工厂A/新名称",
    "description": "新描述",
    "source": "direct",
    "metadata": {
      "key": "value"
    },
    "iotData": [...],
    "kbTags": [],
    "createdAt": 1707568800000,
    "updatedAt": 1707568801000,
    "children": []
  }
}
```

### 1.6 删除节点

**接口**：`DELETE /assets/:id`

**描述**：删除节点（组节点或设备节点）。如果组节点有子节点，删除会失败。

**路径参数**：
- `id` (string, required): 节点 ID

**响应示例**：
```json
{
  "data": null
}
```

**错误响应**（组节点有子节点）：
```json
{
  "error": 5000,
  "message": "cannot delete group node with children"
}
```

## 2. 模板管理接口

### 2.1 获取模板列表

**接口**：`GET /templates`

**描述**：获取设备模板列表，支持分页和关键字搜索。

**查询参数**：
- `page` (int, optional): 页码，默认 1
- `pageSize` (int, optional): 每页数量，默认 100，最大 1000
- `keyword` (string, optional): 关键字搜索（模板名称）

**响应示例**：
```json
{
  "data": {
    "items": [
      {
        "id": "template-001",
        "name": "泵类设备模板",
        "description": "标准泵类设备模板",
        "metadata": [
          {
            "key": "deviceType",
            "value": "pump"
          }
        ],
        "iotData": [
          {
            "name": "temp",
            "type": "measurement",
            "dataType": "Double",
            "mapping": "factory/${Area_Name}/${Device_Name}/temp",
            "jsonPath": "$.temp"
          }
        ],
        "kbTags": ["pump-manual"],
        "params": [],
        "createdAt": 1710000000000,
        "updatedAt": 1710000000000
      }
    ],
    "total": 10,
    "page": 1,
    "pageSize": 100
  }
}
```

### 2.2 获取单个模板

**接口**：`GET /templates/:id`

**描述**：根据 ID 获取单个设备模板。

**路径参数**：
- `id` (string, required): 模板 ID

**响应示例**：
```json
{
  "data": {
    "id": "template-001",
    "name": "泵类设备模板",
    "description": "标准泵类设备模板",
    "metadata": [...],
    "iotData": [...],
    "kbTags": [...],
    "params": [],
    "createdAt": 1710000000000,
    "updatedAt": 1710000000000
  }
}
```

### 2.3 创建模板

**接口**：`POST /templates`

**描述**：创建新的设备模板。

**请求体**：
```json
{
  "name": "泵类设备模板",
  "description": "标准泵类设备模板",
  "metadata": [
    {
      "key": "deviceType",
      "value": "pump"
    }
  ],
  "iotData": [
    {
      "name": "temp",
      "type": "measurement",
      "dataType": "Double",
      "mapping": "factory/${Area_Name}/${Device_Name}/temp",
      "jsonPath": "$.temp"
    }
  ],
  "kbTags": ["pump-manual"]
}
```

**响应示例**：
```json
{
  "data": {
    "id": "template-001",
    "name": "泵类设备模板",
    "description": "标准泵类设备模板",
    "metadata": [...],
    "iotData": [...],
    "kbTags": [...],
    "params": [],
    "createdAt": 1710000000000,
    "updatedAt": 1710000000000
  }
}
```

### 2.4 更新模板

**接口**：`PUT /templates/:id`

**描述**：更新设备模板。

**路径参数**：
- `id` (string, required): 模板 ID

**请求体**：
```json
{
  "name": "新名称",           // 可选
  "description": "新描述",    // 可选
  "metadata": [...],          // 可选
  "iotData": [...],           // 可选
  "kbTags": [...]             // 可选
}
```

**部分更新说明**：本接口支持部分更新。请求体中仅需包含要更新的字段，未传字段保持不变。模板信息页上的「编辑元数据」「编辑 IoT 数据」「编辑知识库关联」可分别只传 `metadata`、`iotData`、`kbTags` 进行单块更新。

**响应示例**：
```json
{
  "data": {
    "id": "template-001",
    "name": "新名称",
    "description": "新描述",
    "metadata": [...],
    "iotData": [...],
    "kbTags": [...],
    "params": [],
    "createdAt": 1710000000000,
    "updatedAt": 1710000000000
  }
}
```

### 2.5 删除模板

**接口**：`DELETE /templates/:id`

**描述**：删除设备模板。如果有设备使用此模板，删除会失败。

**路径参数**：
- `id` (string, required): 模板 ID

**响应示例**：
```json
{
  "data": null
}
```

**错误响应**（有设备使用此模板）：
```json
{
  "error": 5000,
  "message": "cannot delete template: 5 device(s) are using this template"
}
```

### 2.6 从模板创建设备

**接口**：`POST /templates/:id/create-device`

**描述**：从模板实例化创建设备节点。

**路径参数**：
- `id` (string, required): 模板 ID

**请求体**：
```json
{
  "name": "设备001",
  "parentId": "group-001"  // 必填，父组节点 ID
}
```

**响应示例**：
```json
{
  "data": {
    "id": "device-001",
    "type": "device",
    "name": "设备001",
    "alias": "",
    "namespace": "工厂A/设备001",
    "description": "标准泵类设备模板",
    "source": "template",
    "templateId": "template-001",
    "metadata": {
      "deviceType": "pump"
    },
    "iotData": [
      {
        "name": "temp",
        "type": "measurement",
        "dataType": "Double",
        "mapping": "factory/${Area_Name}/${Device_Name}/temp",
        "jsonPath": "$.temp"
      }
    ],
    "kbTags": ["pump-manual"],
    "createdAt": 1707568800000,
    "updatedAt": 1707568800000,
    "children": []
  }
}
```

## 3. 错误码

| 错误码 | 说明 |
|--------|------|
| 0 | 成功（仅 data 有值时使用） |
| 1001 | 参数错误（CodeInvalidParams） |
| 1002 | 资源不存在（CodeResourceNotFound） |
| 1003 | 资源已存在（CodeResourceExists） |
| 1004 | 未授权（CodeUnauthorized） |
| 1005 | 未找到（CodeNotFound） |
| 2001 | MQTT 连接失败 |
| 2002 | MQTT 配置无效 |
| 5000 | 内部服务器错误（CodeInternalError） |

## 4. 数据类型说明

### 4.1 节点类型（NodeType）
- `group`: 组节点
- `device`: 设备节点

### 4.2 数据源（Source）
- `direct`: 直接创建
- `template`: 从模板创建

### 4.3 IoT 数据类型（DataType）
- `Boolean`: 布尔值
- `Integer`: 整数
- `Double`: 浮点数
- `String`: 字符串

### 4.4 IoT 点位类型（PointType）
- `measurement`: 测量数据
- `computed-formula`: 计算数据（公式）
- `computed-window`: 计算数据（时间窗口）

## 5. 注意事项

1. **组节点**：可以包含子节点（组节点或设备节点），不能直接挂载 IoT 数据点
2. **设备节点**：不能包含子节点，是数据的最终载体，可以挂载 IoT 数据点
3. **命名空间（namespace）**：自动生成，格式为 `父节点路径/当前节点名称`，用于 UNS 和 MQTT Topic
4. **别名（alias）**：支持中文，用于用户展示，可与 name 不同
5. **元数据（Metadata）**：组/设备节点为 `{ key: value }` 键值对；模板为 `[{ key, value }]` 数组
6. **知识库关联标签（kbTags）**：字符串数组，用于关联 M3 知识库文档。MQTT 发布时，`kbTags` 会填充到 payload 的 `tags` 字段中。

### 5.1 JSONPath 规范（iotData.jsonPath）

从 MQTT Payload 提取值时，`jsonPath` 遵循标准 JSONPath 语法：

| 规范 | 示例 |
|------|------|
| **标准格式**（推荐） | ✅ `$.temp`、`$.values.temp`、`$.device.sensors[0].value` |
| **兼容格式** | ✅ `temp`、`values.temp`（自动等价于 `$.temp`、`$.values.temp`） |
| **根对象** | `$` 或空字符串表示整个 JSON |
| **嵌套访问** | `$.device.id`、`$.sensors[0].value` |

**说明**：系统兼容两种格式（带 `$` 和不带 `$`），建议使用标准格式（带 `$`），但两种格式都能正常工作。

详细说明见 [M1-MQTT数据处理存储开发文档](./M1-MQTT数据处理存储开发文档.md) 第 2.3.1 节。

