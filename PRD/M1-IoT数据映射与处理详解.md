# M1 - IoT 数据映射与处理详解

> **版本**: v1.0
> **最后更新**: 2026-02-28
> **适用范围**: M1 工业数据建模模块（UNS Engine）
> **目标**: 详细说明 MQTT 数据如何映射到 IoT 点位,以及数据处理的完整流程

---

## 文档目录

- [1. 概述](#1-概述)
- [2. IoT 数据映射架构](#2-iot-数据映射架构)
- [3. MQTT Topic 映射机制](#3-mqtt-topic-映射机制)
- [4. Payload 解析与 JSONPath](#4-payload-解析与-jsonpath)
- [5. 数据类型与转换](#5-数据类型与转换)
- [6. 数据处理流程](#6-数据处理流程)
- [7. 计算点位处理](#7-计算点位处理)
- [8. 配置示例与最佳实践](#8-配置示例与最佳实践)
- [9. 故障排查指南](#9-故障排查指南)

---

## 1. 概述

### 1.1 什么是 IoT 数据映射

IoT 数据映射是指将 **MQTT 消息**（Topic + Payload）映射到 **资产模型中的数据点位**的过程。这个过程包括：

1. **Topic 映射**：根据 MQTT Topic 找到对应的设备和点位
2. **Payload 解析**：从 JSON Payload 中提取特定字段的值
3. **类型转换**：将提取的值转换为点位配置的数据类型
4. **数据写入**：将转换后的数据写入 Datalayers 时序库和内存缓存

### 1.2 为什么需要数据映射

工业场景中,设备通过 MQTT 上报数据,但不同厂商的设备数据格式千差万别:

**问题示例**:
```json
// 设备 A 的数据格式
{"temperature": 25.5, "humidity": 60.0}

// 设备 B 的数据格式
{"data": {"temp": 25.5, "hum": 60.0}, "ts": 1234567890}

// 设备 C 的数据格式
{"sensors": [{"id": 1, "value": 25.5}, {"id": 2, "value": 60.0}]}
```

通过 **IoT 数据映射**,M1 可以将这些不同格式的数据统一映射到标准的资产模型中,实现：
- ✅ 统一的数据存储格式
- ✅ 统一的数据查询接口
- ✅ 统一的数据分析和可视化

### 1.3 核心概念

| 概念 | 说明 | 示例 |
|------|------|------|
| **MQTT Topic** | 设备上报数据的主题 | `factory/z1/device-001/temp` |
| **Payload** | 消息内容（通常是 JSON） | `{"tag1": 25.5, "tag2": 60.0}` |
| **IoT 点位** | 资产模型中的数据点 | 温度点位、湿度点位 |
| **JSONPath** | 从 JSON 中提取值的路径表达式 | `$.tag1` |
| **数据类型** | 点位的数据类型 | Boolean / Integer / Double / String |
| **映射规则** | Topic + JSONPath 的配置 | Topic: `factory/+/+/temp`, JSONPath: `$.tag1` |

---

## 2. IoT 数据映射架构

### 2.1 整体架构图

```
┌─────────────────────────────────────────────────────────────┐
│                      EMQX MQTT Broker                        │
│  Topic: factory/z1/device-001/temp                           │
│  Payload: {"tag1": 25.5, "tag2": 60.0, "tag3": true}        │
└────────────────────────┬────────────────────────────────────┘
                         │ MQTT Subscribe
                         ▼
┌─────────────────────────────────────────────────────────────┐
│              M1 Ingestion Engine (数据接入引擎)              │
│                                                              │
│  ┌─────────────────────────────────────────────────────┐    │
│  │  1. Topic Index (Topic 映射索引)                     │    │
│  │     - 精确匹配: factory/z1/device-001/temp           │    │
│  │     - 通配符匹配: factory/+/device/+/temp            │    │
│  │     └─> PointRef: {asset_id, point_id, jsonPath...} │    │
│  └─────────────────────────────────────────────────────┘    │
│                         │                                    │
│                         ▼                                    │
│  ┌─────────────────────────────────────────────────────┐    │
│  │  2. Parser (Payload 解析器)                          │    │
│  │     - 解析 JSON: {"tag1": 25.5, ...}                │    │
│  │     - JSONPath 提取: $.tag1 → 25.5                   │    │
│  │     - 类型转换: 25.5 → Double                        │    │
│  │     └─> Measurement: {asset_id, value, timestamp}    │    │
│  └─────────────────────────────────────────────────────┘    │
│                         │                                    │
│                         ▼                                    │
│  ┌───────────────────┬─────────────────────────────────┐    │
│  │  3a. 内存缓存      │  3b. BatchWriter (批量写入器)    │    │
│  │  (UNS Runtime)    │      - 批量聚合 (1000条/20ms)    │    │
│  │  - 最新值更新      │      - 写入 Datalayers          │    │
│  │  - < 1ms 查询     │      - 健康检查                  │    │
│  └───────────────────┴─────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                  Datalayers (时序数据库)                      │
│  Table: m1_metrics                                           │
│  Data: (time, asset_id, metric_path, value...)               │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 数据映射流程

```
MQTT 消息到达
  ↓
解析 JSON Payload
  ↓
Topic Index 查找点位列表
  ↓
遍历点位列表
  ├─ JSONPath 提取值
  ├─ 类型转换
  └─ 构建 Measurement
  ↓
更新内存缓存 (同步)
  ↓
写入批量队列 (异步)
  ↓
批量写入 Datalayers
```

---

## 3. MQTT Topic 映射机制

### 3.1 Topic 映射配置

每个 IoT 数据点位都有一个 `mapping` 字段,用于配置该点位对应的 MQTT Topic。

**数据模型**:
```typescript
interface IotDataPoint {
  id: string;
  name: string;                    // 点位名称,如 "temp"
  type: "measurement";             // 点位类型
  dataType: "Double";              // 数据类型
  mapping: string;                 // MQTT Topic 映射
  jsonPath?: string;               // JSON 路径
}
```

**示例**:
```json
{
  "id": "point-001",
  "name": "temp",
  "type": "measurement",
  "dataType": "Double",
  "mapping": "factory/z1/device-001/temp",
  "jsonPath": "$.tag1"
}
```

### 3.2 Topic 匹配规则

M1 支持两种 Topic 匹配方式:

#### 3.2.1 精确匹配

**配置**:
```json
{
  "mapping": "factory/z1/device-001/temp"
}
```

**匹配**:
- ✅ `factory/z1/device-001/temp`
- ❌ `factory/z1/device-002/temp`
- ❌ `factory/z1/device-001/humidity`

#### 3.2.2 通配符匹配 (MQTT 标准)

MQTT 支持两种通配符:

| 通配符 | 说明 | 示例 |
|--------|------|------|
| `+` | 单级通配符,匹配一个层级 | `factory/+/device/+/temp` |
| `#` | 多级通配符,匹配所有后续层级 | `factory/#` |

**示例 1: 单级通配符 `+`**
```json
{
  "mapping": "factory/+/device-001/temp"
}
```

匹配:
- ✅ `factory/z1/device-001/temp`
- ✅ `factory/z2/device-001/temp`
- ❌ `factory/z1/z2/device-001/temp` (多级)

**示例 2: 多级通配符 `#`**
```json
{
  "mapping": "factory/#"
}
```

匹配:
- ✅ `factory/z1/device-001/temp`
- ✅ `factory/z1/z2/device-001/temp`
- ✅ `factory/anything/goes/here`

**示例 3: 组合使用**
```json
{
  "mapping": "factory/+/device/+/#"
}
```

匹配:
- ✅ `factory/z1/device/001/temp`
- ✅ `factory/z1/device/001/data/sensor1`
- ❌ `factory/device/001/temp` (缺少中间层级)

### 3.3 Topic 索引构建

M1 在启动时会从 PostgreSQL 加载所有启用的点位,构建 **Topic 映射索引**:

```go
type TopicIndex struct {
    // 精确匹配索引
    exactMap map[string][]PointRef

    // 通配符匹配索引
    wildcardPatterns []WildcardPattern

    // 点位元数据缓存
    pointMetadataCache map[string]*PointMetadata
}
```

**查找流程**:
```
收到 MQTT 消息 (Topic: "factory/z1/device-001/temp")
  ↓
1. 先查 exactMap["factory/z1/device-001/temp"]
  ↓
2. 如果未找到,遍历 wildcardPatterns 进行匹配
  ↓
3. 返回匹配的点位列表 []PointRef
```

### 3.4 Topic 订阅管理

M1 会根据所有点位的 `mapping` 配置,汇总出需要订阅的 Topic 列表 (最多 1000 条):

```
点位 1: factory/+/device-001/temp
点位 2: factory/+/device-001/humidity
点位 3: factory/z2/device-002/temp

订阅列表:
- factory/+/device-001/temp
- factory/+/device-001/humidity
- factory/z2/device-002/temp
```

**注意事项**:
- 全局订阅上限: **1000 条 Topic**
- 订阅去重: 相同的 Topic 只订阅一次
- 动态刷新: 点位变更后,自动刷新订阅列表

---

## 4. Payload 解析与 JSONPath

### 4.1 JSONPath 基础语法

M1 使用 `jsonPath` 字段指定从 MQTT Payload 中提取值的路径。

#### 4.1.1 基本语法

| 语法元素 | 说明 | 示例 |
|---------|------|------|
| `$` | 根元素 | `$` |
| `.` | 点运算符,访问子元素 | `$.device.id` |
| `[]` | 方括号,访问数组或属性 | `$.sensors[0]` |
| `*` | 通配符,匹配所有元素 | `$.sensors[*]` |
| `..` | 递归下降,搜索所有层级 | `$..value` |

#### 4.1.2 支持的格式

M1 兼容两种 JSONPath 格式:

| 格式 | 示例 | 说明 |
|------|------|------|
| **标准格式** (推荐) | `$.temp` | 必须以 `$` 开头 |
| **兼容格式** | `temp` | 自动等价于 `$.temp` |

### 4.2 常用场景示例

#### 4.2.1 简单扁平结构

**Payload**:
```json
{
  "temperature": 25.5,
  "humidity": 60.0,
  "pressure": 1013.25
}
```

**点位配置**:
```json
{
  "name": "temp",
  "jsonPath": "$.temperature",
  "dataType": "Double"
}
```

**结果**: 提取值 `25.5`

#### 4.2.2 嵌套对象结构

**Payload**:
```json
{
  "data": {
    "temp": 25.5,
    "hum": 60.0
  },
  "ts": 1234567890
}
```

**点位配置**:
```json
{
  "name": "temp",
  "jsonPath": "$.data.temp",
  "dataType": "Double"
}
```

**结果**: 提取值 `25.5`

#### 4.2.3 数组结构

**Payload**:
```json
{
  "sensors": [
    {"id": 1, "value": 25.5},
    {"id": 2, "value": 60.0}
  ]
}
```

**点位配置 - 方法 1: 使用索引**
```json
{
  "name": "temp",
  "jsonPath": "$.sensors[0].value",
  "dataType": "Double"
}
```

**结果**: 提取值 `25.5`

**点位配置 - 方法 2: 使用过滤器**
```json
{
  "name": "temp",
  "jsonPath": "$.sensors[?(@.id==1)].value",
  "dataType": "Double"
}
```

**结果**: 提取值 `25.5` (匹配 `id==1` 的传感器)

#### 4.2.4 深层嵌套

**Payload**:
```json
{
  "device": {
    "id": "sensor001",
    "metadata": {
      "location": {
        "room": "301",
        "floor": 3
      }
    },
    "sensors": [
      {"type": "temperature", "value": 25.5}
    ]
  }
}
```

**点位配置**:
```json
{
  "name": "room",
  "jsonPath": "$.device.metadata.location.room",
  "dataType": "String"
}
```

**结果**: 提取值 `"301"`

#### 4.2.5 递归搜索

**Payload**:
```json
{
  "device": {
    "sensors": {
      "temperature": {
        "value": 25.5
      },
      "humidity": {
        "value": 60.0
      }
    }
  }
}
```

**点位配置**:
```json
{
  "name": "temp",
  "jsonPath": "$..temperature.value",
  "dataType": "Double"
}
```

**结果**: 提取值 `25.5` (递归查找所有 `temperature.value`)

### 4.3 JSONPath 特殊情况

#### 4.3.1 空 JSONPath 或 `$`

如果 `jsonPath` 为空字符串或 `"$"`,系统会返回整个 JSON 对象:

**Payload**:
```json
{"temp": 25.5, "hum": 60.0}
```

**点位配置**:
```json
{
  "name": "raw_data",
  "jsonPath": "$",
  "dataType": "String"
}
```

**结果**: 提取值 `"{\"temp\":25.5,\"hum\":60.0}"` (JSON 序列化为字符串)

#### 4.3.2 数组返回值

**Payload**:
```json
{"sensors": [{"value": 25.5}, {"value": 60.0}]}
```

**点位配置**:
```json
{
  "name": "all_values",
  "jsonPath": "$.sensors[*].value"
}
```

**结果**: 返回数组 `[25.5, 60.0]` → **类型转换失败,点位被跳过**

**解决方案**: 使用索引访问单个元素
```json
{
  "jsonPath": "$.sensors[0].value"
}
```

#### 4.3.3 值为 null 或缺失

**Payload**:
```json
{"temp": null, "hum": 60.0}
```

**点位配置**:
```json
{
  "name": "temp",
  "jsonPath": "$.temp"
}
```

**结果**: 提取值 `null` → **点位被跳过,不写入数据库**

### 4.4 JSONPath 最佳实践

#### ✅ 推荐做法

1. **使用标准格式** (以 `$` 开头)
   ```json
   "jsonPath": "$.device.temperature"
   ```

2. **优先使用精确路径** (避免递归搜索)
   ```json
   // ✅ 推荐
   "jsonPath": "$.device.temperature"

   // ⚠️ 避免 (性能较差)
   "jsonPath": "$..temperature"
   ```

3. **数组访问使用索引**
   ```json
   // ✅ 推荐
   "jsonPath": "$.sensors[0].value"

   // ❌ 避免 (返回数组)
   "jsonPath": "$.sensors[*].value"
   ```

4. **类型匹配**
   ```json
   {
     "jsonPath": "$.temperature",
     "dataType": "Double"  // 确保提取的值是数字
   }
   ```

#### ❌ 避免的做法

1. 使用 `..` 递归搜索 (除非必要)
2. 使用 `[*]` 返回数组
3. JSONPath 提取的值类型与 `dataType` 不匹配
4. 过深的嵌套层级 (超过 5 层)

---

## 5. 数据类型与转换

### 5.1 支持的数据类型

M1 支持 **4 种数据类型**:

| dataType 值 | 前端显示 | 说明 | 运行时类型 (int8) |
|------------|----------|------|------------------|
| `"1"` | Boolean | 布尔值 | 1 |
| `"2"` | Integer | 整数 | 2 |
| `"3"` | Double | 浮点数 | 3 |
| `"4"` | String | 字符串 | 4 |

**存储说明**:
- PostgreSQL 中 `iot_points.data_type` 存储为字符串 `"1"`/`"2"`/`"3"`/`"4"`
- 运行时转换为整数 `1`/`2`/`3`/`4` 提升性能

### 5.2 类型转换规则

#### 5.2.1 Boolean (dataType=1)

**转换规则**:

| 输入值 | 转换结果 |
|--------|----------|
| `true` | `true` |
| `false` | `false` |
| `1` / `1.0` / 非零数字 | `true` |
| `0` / `0.0` | `false` |
| `"true"` / `"True"` | `true` |
| `"false"` / `"False"` | `false` |
| 其他字符串 | 转换失败,点位跳过 |

**示例**:
```json
// Payload
{"running": true, "enabled": 1, "alarm": "true"}

// 点位配置
{
  "name": "running",
  "jsonPath": "$.running",
  "dataType": "1"  // Boolean
}

// 结果
true
```

#### 5.2.2 Integer (dataType=2)

**转换规则**:

| 输入值 | 转换结果 |
|--------|----------|
| `123` | `123` |
| `123.7` | `123` (截断小数部分) |
| `"123"` | `123` |
| `"123.7"` | 转换失败,点位跳过 |
| `true` | 转换失败,点位跳过 |

**示例**:
```json
// Payload
{"count": 100, "temp": 25.5, "id": "123"}

// 点位配置
{
  "name": "count",
  "jsonPath": "$.count",
  "dataType": "2"  // Integer
}

// 结果
100
```

#### 5.2.3 Double (dataType=3)

**转换规则**:

| 输入值 | 转换结果 |
|--------|----------|
| `25.5` | `25.5` |
| `25` | `25.0` |
| `"25.5"` | `25.5` |
| `"25"` | `25.0` |
| `true` | 转换失败,点位跳过 |

**示例**:
```json
// Payload
{"temp": 25.5, "count": 100, "value": "123.45"}

// 点位配置
{
  "name": "temp",
  "jsonPath": "$.temp",
  "dataType": "3"  // Double
}

// 结果
25.5
```

#### 5.2.4 String (dataType=4)

**转换规则**:

| 输入值 | 转换结果 |
|--------|----------|
| `"hello"` | `"hello"` |
| `25.5` | `"25.5"` |
| `true` | `"true"` |
| `{"a": 1}` | `"{\"a\":1}"` (JSON 序列化) |

**示例**:
```json
// Payload
{"status": "running", "temp": 25.5}

// 点位配置
{
  "name": "status",
  "jsonPath": "$.status",
  "dataType": "4"  // String
}

// 结果
"running"
```

### 5.3 类型转换失败处理

当类型转换失败时,该点位的数据会被跳过,不写入数据库:

**失败情形**:

| 情形 | 处理 | 监控指标 |
|------|------|---------|
| JSONPath 不存在或出错 | 点位跳过,记录警告日志 | `PointsSkippedJsonPath++` |
| convertValue 失败 | 点位跳过,记录警告日志 | `PointsSkippedConvert++` |
| 提取值为 null | 点位跳过 | `PointsSkippedNull++` |
| 类型断言不匹配 | 点位跳过,记录警告日志 | `PointsSkippedTypeMismatch++` |
| JSONPath 返回数组 | 点位跳过 | `PointsSkippedConvert++` |

**示例**:
```json
// Payload
{"temp": "invalid"}

// 点位配置
{
  "name": "temp",
  "jsonPath": "$.temp",
  "dataType": "3"  // Double
}

// 结果
转换失败 ("invalid" 无法转为 Double),点位被跳过
日志: WARN - Failed to extract value for point temp (JSONPath: $.temp)
```

### 5.4 类型转换最佳实践

1. **确保 Payload 类型与配置匹配**
   ```json
   // ✅ 推荐
   Payload: {"temp": 25.5}
   Config: {"jsonPath": "$.temp", "dataType": "3"}

   // ❌ 避免
   Payload: {"temp": "25.5"}  // 字符串
   Config: {"jsonPath": "$.temp", "dataType": "3"}  // Double
   ```

2. **使用 String 类型作为兜底**
   - 如果不确定 Payload 类型,可以先用 String 类型接收
   - 后续再通过计算点位进行类型转换

3. **在设备端规范 Payload 格式**
   - 数值类型用数字,不用字符串
   - 布尔值用 `true`/`false`,不用 `1`/`0`

---

## 6. 数据处理流程

### 6.1 完整数据流

```
┌──────────────────────────────────────────────────────────┐
│  1. MQTT 消息到达                                         │
│     Topic: factory/z1/device-001/temp                    │
│     Payload: {"tag1": 25.5, "tag2": 60.0, "tag3": true}  │
└────────────────┬─────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  2. Parser: 解析 JSON Payload                            │
│     - JSON 解析失败 → 整条消息丢弃,MessagesDropped++     │
│     - 解析成功 → 继续                                     │
└────────────────┬─────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  3. Topic Index: 查找点位列表                            │
│     TopicIndex.FindPointsByTopic(topic)                  │
│     - 先查精确匹配                                        │
│     - 再查通配符匹配                                      │
│     → 返回 []PointRef                                    │
└────────────────┬─────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  4. 遍历点位列表 (批量提取优化)                          │
│     for point in points:                                 │
│       - ExtractValue(jsonPath, dataType)                 │
│       - 提取失败 → 该点位跳过,记录警告                    │
│       - 提取成功 → 构建 Measurement                       │
└────────────────┬─────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  5. 批量写入队列                                          │
│     BatchWriter.WriteBatch(measurements)                 │
│     - 队列满 → 丢弃,MessagesDropped++,记录告警           │
│     - 队列未满 → 入队                                     │
│     - MessagesReceived++                                 │
└────────────────┬─────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  6. 更新内存缓存 (同步)                                   │
│     LatestValueCache.UpdateBatch(measurements)           │
│     - 每个点位独立时间戳                                  │
└──────────────────────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  7. 批量聚合器触发                                        │
│     - 定时触发: 20ms (即使只有 1 条也写入)                │
│     - 数量触发: 达到 1000 条                              │
└────────────────┬─────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  8. 健康检查                                              │
│     - 如果 Datalayers unhealthy → 跳过写入,记录告警      │
│     - 如果 healthy → 继续写入                             │
└────────────────┬─────────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────────┐
│  9. 批量写入 Datalayers                                   │
│     - 构建批量 INSERT SQL                                 │
│     - 执行写入                                            │
│     - 成功: MeasurementsWritten += count                 │
│     - 失败: WriteErrors++,记录错误日志,不重试             │
└──────────────────────────────────────────────────────────┘
```

### 6.2 同一 Topic 多数据点优化

**场景**: 一条 MQTT 消息包含多个数据点

```json
// Topic
factory/z1/device-001/data

// Payload
{
  "tag1": 25.5,
  "tag2": 60.0,
  "tag3": true,
  "tag4": "running"
}

// 配置了 4 个点位
Point 1: jsonPath = "$.tag1", dataType = Double
Point 2: jsonPath = "$.tag2", dataType = Double
Point 3: jsonPath = "$.tag3", dataType = Boolean
Point 4: jsonPath = "$.tag4", dataType = String
```

**优化策略**:

1. **JSON 解析缓存**: 同一 Topic 的消息,解析一次 JSON,复用给多个点位
2. **批量处理**: 同一 Topic 的多个点位,批量构建 Measurement,减少遍历
3. **批量写入**: 使用 `WriteBatch()` 方法,一次性写入队列

**性能对比**:

| 策略 | JSON 解析次数 | 写入队列次数 |
|------|--------------|-------------|
| 未优化 | 4 次 | 4 次 |
| 优化后 | 1 次 | 1 次 (批量) |

### 6.3 批量写入策略

**配置**:
```yaml
ingestion:
  batch:
    size: 1000        # 批量大小
    timeout: "20ms"  # 批量超时 (固定)
    maxQueueSize: 10000  # 队列最大长度
```

**触发条件** (满足任一即写入):
- 批量大小达到 **1000 条**
- 定时器触发 (**20ms**,即使只有 1 条也写入)

**队列满策略**:
- 队列满时 → 丢弃消息
- 记录告警日志
- 更新监控指标 (`MessagesDropped++`)

**写入失败处理**:
- 记录错误日志
- 不重试 (避免阻塞)
- 更新监控指标 (`WriteErrors++`)

### 6.4 健康检查机制

**检查间隔**: **15 秒**

**检查流程**:
```
1. healthCheck() 协程定时执行
2. 测试 Datalayers 连接 (执行简单查询)
3. 检查成功:
   - 设置 healthy = true
   - 如果之前 unhealthy,记录恢复日志
4. 检查失败:
   - 设置 healthy = false
   - 记录告警日志
   - 暂停写入
5. 恢复后:
   - 自动恢复写入
   - 记录恢复日志
```

---

## 7. 计算点位处理

### 7.1 计算点位类型

M1 支持两种计算点位:

| 类型 | 说明 | 示例 |
|------|------|------|
| `computed-formula` | 基于公式计算 | `temp_f = temp_c * 1.8 + 32` |
| `computed-window` | 基于时间窗口聚合 | `avg_temp = AVG(temp, 1h)` |

### 7.2 计算点位与 EKuiper 协同

**流程**:

```
1. 用户在 M1 中配置计算点位
   - 公式: "temp_c * 1.8 + 32"
   - 时间窗口: "AVG(temp, 1h)"

2. M1 将规则转换为 EKuiper 规则
   - CREATE STREAM ...
   - SELECT temp_c * 1.8 + 32 AS temp_f ...

3. EKuiper 订阅原始测量数据 (从 MQTT)
   - 执行计算

4. EKuiper 将计算结果通过 MQTT 回传给 M1
   - Topic: dl/asset/{assetId}/point/{pointId}/value
   - Payload: {"value": 77.0}

5. M1 接收计算结果
   - 视为普通测量数据
   - 写入 Datalayers + 更新缓存
```

**配置示例**:

```json
{
  "name": "temp_fahrenheit",
  "type": "computed-formula",
  "dataType": "Double",
  "mapping": "computed/temp_fahrenheit",
  "config": {
    "formula": "temp_celsius * 1.8 + 32",
    "dependencies": ["temp_celsius"]
  }
}
```

---

## 8. 配置示例与最佳实践

### 8.1 完整配置示例

#### 场景: 监控温湿度传感器

**设备信息**:
- 设备路径: `factory1/workshop1/device001`
- MQTT Topic: `factory1/workshop1/device001`
- Payload 格式:
  ```json
  {
    "data": {
      "temperature": 25.5,
      "humidity": 60.0,
      "timestamp": 1234567890
    },
    "status": "online"
  }
  ```

**点位配置**:

```json
{
  "device": {
    "id": "device-001",
    "name": "温湿度传感器001",
    "iotData": [
      {
        "name": "temperature",
        "type": "measurement",
        "dataType": "3",  // Double
        "mapping": "factory1/workshop1/device001",
        "jsonPath": "$.data.temperature",
        "description": "温度"
      },
      {
        "name": "humidity",
        "type": "measurement",
        "dataType": "3",  // Double
        "mapping": "factory1/workshop1/device001",
        "jsonPath": "$.data.humidity",
        "description": "湿度"
      },
      {
        "name": "status",
        "type": "measurement",
        "dataType": "4",  // String
        "mapping": "factory1/workshop1/device001",
        "jsonPath": "$.status",
        "description": "设备状态"
      }
    ]
  }
}
```

**数据流示例**:

```
1. MQTT 消息到达
   Topic: factory1/workshop1/device001
   Payload: {"data": {"temperature": 25.5, "humidity": 60.0}, "status": "online"}

2. Topic Index 查找
   找到 3 个点位: temperature, humidity, status

3. 批量提取
   - temperature: $.data.temperature → 25.5 (Double)
   - humidity: $.data.humidity → 60.0 (Double)
   - status: $.status → "online" (String)

4. 构建 3 条 Measurement

5. 批量写入队列 + 更新缓存

6. 20ms 后批量写入 Datalayers
```

### 8.2 最佳实践清单

#### ✅ 配置规范

1. **使用标准 JSONPath 格式**
   ```json
   "jsonPath": "$.data.temperature"  // ✅
   ```

2. **Topic 使用通配符减少配置**
   ```json
   // ✅ 推荐 (适用多个设备)
   "mapping": "factory/+/device/+/data"

   // ⚠️ 避免 (每个设备一个配置)
   "mapping": "factory/z1/device001/data"
   ```

3. **点位命名规范**
   ```json
   "name": "temp"           // ✅ 简洁
   "name": "temperature"    // ✅ 清晰
   "name": "设备温度"        // ❌ 避免中文
   ```

4. **添加描述字段**
   ```json
   {
     "name": "temp",
     "description": "温度传感器 (单位: °C, 范围: -40~80)"
   }
   ```

#### ✅ Payload 设计规范

1. **使用扁平化结构** (推荐)
   ```json
   // ✅ 推荐
   {"temp": 25.5, "hum": 60.0}

   // ⚠️ 避免过深嵌套
   {"device": {"sensors": {"data": {"temp": 25.5}}}}
   ```

2. **数值类型用数字,不用字符串**
   ```json
   // ✅ 推荐
   {"temp": 25.5}

   // ❌ 避免
   {"temp": "25.5"}
   ```

3. **布尔值用 true/false**
   ```json
   // ✅ 推荐
   {"running": true}

   // ⚠️ 兼容但不推荐
   {"running": 1}
   ```

#### ✅ 性能优化

1. **同一 Topic 发送多个点位** (减少消息数)
   ```json
   // ✅ 推荐 (1 条消息)
   {"temp": 25.5, "hum": 60.0, "pressure": 1013}

   // ❌ 避免 (3 条消息)
   Topic: .../temp,   Payload: {"value": 25.5}
   Topic: .../hum,    Payload: {"value": 60.0}
   Topic: .../pressure, Payload: {"value": 1013}
   ```

2. **控制 Topic 数量** (全局 ≤ 1000)
   - 使用通配符减少 Topic 数量
   - 合并相似设备的 Topic

3. **避免高频发送** (建议 ≤ 1 次/秒)
   - 设备端聚合数据后再发送
   - 使用变化检测 (值变化才发送)

---

## 9. 故障排查指南

### 9.1 常见问题

#### 问题 1: 数据未写入 Datalayers

**症状**: MQTT 消息已发送,但 Datalayers 中查询不到数据

**排查步骤**:

1. **检查 MQTT 连接状态**
   ```
   GET /api/v1/m1/mqtt/status

   Response: {"connected": true, "subscribedTopics": 100}
   ```

2. **检查监控指标**
   ```
   GET /api/v1/m1/ingestion/metrics

   Response: {
     "messagesReceived": 1000,   // 接收消息数
     "messagesDropped": 10,       // 丢弃消息数
     "measurementsWritten": 5000, // 写入数据条数
     "writeErrors": 5             // 写入错误次数
   }
   ```

3. **查看日志**
   ```
   grep "Failed to extract value" m1.log
   grep "Parse error" m1.log
   grep "Datalayers write error" m1.log
   ```

**常见原因**:

| 原因 | 解决方案 |
|------|---------|
| Topic 未匹配到点位 | 检查点位的 `mapping` 配置是否正确 |
| JSONPath 提取失败 | 检查 `jsonPath` 是否正确,使用在线工具测试 |
| 类型转换失败 | 检查 Payload 值类型与 `dataType` 是否匹配 |
| Datalayers 连接失败 | 检查 Datalayers 健康状态 |
| 队列满丢弃 | 检查 `messagesDropped` 指标,调大 `maxQueueSize` |

#### 问题 2: 部分点位有数据,部分点位无数据

**症状**: 同一设备的某些点位有数据,某些点位无数据

**排查步骤**:

1. **检查点位配置**
   ```
   GET /api/v1/m1/assets/{assetId}

   查看 iotData 数组中的点位配置
   ```

2. **检查 MQTT Payload**
   ```
   使用 MQTT 客户端订阅 Topic,查看实际 Payload
   ```

3. **检查 JSONPath**
   ```
   使用在线 JSONPath 测试工具验证路径是否正确
   ```

**常见原因**:

| 原因 | 解决方案 |
|------|---------|
| JSONPath 路径错误 | 对比 Payload 结构,修正 `jsonPath` |
| Payload 中值缺失 | 检查设备是否上报了该字段 |
| 值为 null | 系统会跳过 null 值,检查设备端逻辑 |
| 类型不匹配 | 检查 Payload 值类型与 `dataType` 是否匹配 |

#### 问题 3: 数据延迟高

**症状**: 数据写入 Datalayers 延迟超过 1 秒

**排查步骤**:

1. **检查批量写入配置**
   ```yaml
   batch:
     size: 1000
     timeout: "20ms"
   ```

2. **检查队列长度**
   ```
   GET /api/v1/m1/ingestion/metrics

   Response: {
     "queueLength": 9000,      // 当前队列长度
     "maxQueueLength": 10000   // 队列容量
   }
   ```

3. **检查 Datalayers 写入延迟**
   ```
   查看日志中的写入延迟统计
   ```

**常见原因**:

| 原因 | 解决方案 |
|------|---------|
| 批量大小过大 | 减小 `batch.size` (如改为 500) |
| Datalayers 性能瓶颈 | 检查 Datalayers 资源使用情况 |
| 队列积压 | 调大 `maxQueueSize` 或优化设备发送频率 |

### 9.2 调试工具

#### 9.2.1 测试 MQTT 连接

```http
POST /api/v1/m1/mqtt/test

Request:
{
  "host": "localhost",
  "port": 1883,
  "username": "admin",
  "password": "public"
}

Response:
{
  "code": 0,
  "message": "连接成功",
  "data": {
    "connected": true,
    "latency": "10ms"
  }
}
```

#### 9.2.2 查看监控指标

```http
GET /api/v1/m1/ingestion/metrics

Response:
{
  "code": 0,
  "data": {
    "messagesReceived": 100000,
    "messagesDropped": 10,
    "measurementsWritten": 500000,
    "writeErrors": 5,
    "pointsSkippedJsonPath": 100,      // JSONPath 提取失败
    "pointsSkippedConvert": 50,        // 类型转换失败
    "pointsSkippedTypeMismatch": 30,   // 类型断言失败
    "pointsSkippedNull": 20            // 空值被跳过
  }
}
```

#### 9.2.3 查看 MQTT 状态

```http
GET /api/v1/m1/mqtt/status

Response:
{
  "code": 0,
  "data": {
    "connected": true,
    "status": "connected",
    "subscribedTopics": 100
  }
}
```

### 9.3 日志分析

**关键日志关键词**:

| 关键词 | 说明 | 级别 |
|--------|------|------|
| `Failed to extract value` | JSONPath 提取失败 | WARN |
| `Parse error` | JSON 解析失败 | WARN |
| `Datalayers write error` | 写入 Datalayers 失败 | ERROR |
| `Queue full` | 队列满,消息被丢弃 | WARN |
| `Datalayers unhealthy` | Datalayers 健康检查失败 | ERROR |
| `Type mismatch` | 类型断言失败 | WARN |

**日志示例**:

```
2024-01-01 10:00:00 [WARN] Failed to extract value for point temp (JSONPath: $.data.temp)
2024-01-01 10:00:01 [WARN] Parse error for topic factory/z1/device001: invalid JSON
2024-01-01 10:00:02 [ERROR] Datalayers write error: connection refused
2024-01-01 10:00:03 [WARN] Queue full, dropping message
2024-01-01 10:00:04 [ERROR] Datalayers unhealthy, pausing writes
```

---

## 附录

### A. JSONPath 在线测试工具

- [JSONPath Online Evaluator](https://jsonpath.com/)
- [JSONPath Finder](https://jsonpathfinder.com/)

### B. MQTT 测试工具

- [MQTTX](https://mqttx.app/) - 图形化 MQTT 客户端
- [mosquitto_sub](https://mosquitto.org/) - 命令行 MQTT 订阅工具

### C. 参考文档

- [MQTT 通配符规范](https://www.emqx.com/zh/blog/advanced-features-of-mqtt-topics)
- [JSONPath 语法参考](https://goessner.net/articles/JsonPath/)
- [M1 架构设计文档](./M1-架构设计.md)
- [M1 MQTT 数据处理存储开发文档](./M1-MQTT数据处理存储开发文档.md)
- [M1 Datalayers 存储设计](./M1-Datalayers存储设计.md)

---

> **文档版本**: v1.0
> **最后更新**: 2026-02-28
> **维护者**: EMQX DataOps Team
> **反馈**: 如有疑问或建议,请提交 Issue
