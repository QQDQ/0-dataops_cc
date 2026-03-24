# API 测试框架

本目录包含 EMQX DataOps 平台的 HTTP API 测试脚本。

## 目录结构

```
test/
├── README.md              # 本文档
├── config.sh              # 测试配置（URL、Token 等）
├── utils.sh               # 测试工具函数
├── run_all.sh             # 运行所有测试
└── m1/                    # M1 模块测试
    ├── realtime_api_test.sh       # 实时数据 API 测试
    ├── export_import_api_test.sh  # 导入导出 API 测试
    └── test_data/                 # 测试数据（自动生成）
```

## 前置要求

- **服务运行**: 确保 Gateway 和 M1 服务已启动
- **测试数据**: 确保存在测试用的组节点和设备节点
- **依赖工具**: `curl`, `jq`

## 快速开始

### 1. 启动服务

```bash
# 终端 1: 启动 Gateway
cd backend && make run-gateway

# 终端 2: 启动 M1 服务
cd backend && make run-m1
```

### 2. 运行所有测试

```bash
cd backend/test
bash run_all.sh
```

### 3. 运行特定测试

```bash
# 只运行实时数据 API 测试
bash m1/realtime_api_test.sh

# 只运行导入导出 API 测试
bash m1/export_import_api_test.sh
```

## 配置选项

### 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `API_BASE_URL` | `http://localhost:8888` | API 基础地址 |
| `AUTH_TOKEN` | 空 | JWT Token（如需认证） |
| `TEST_DEVICE_PATH` | `f.mydevice1` | 测试用设备路径 |
| `TEST_GROUP_PATH` | `f` | 测试用组路径 |
| `VERBOSE` | `false` | 是否显示详细输出 |
| `COLOR_OUTPUT` | `true` | 是否启用彩色输出 |

### 使用示例

```bash
# 详细模式
VERBOSE=true bash run_all.sh

# 指定测试数据
TEST_DEVICE_PATH="factory1.device1" TEST_GROUP_PATH="factory1" bash run_all.sh

# 指定 API 地址
API_BASE_URL="http://192.168.1.100:8888" bash run_all.sh

# 带认证 Token
AUTH_TOKEN="your-jwt-token" bash run_all.sh
```

## 命令行参数

```bash
bash run_all.sh [选项]

选项:
  -v, --verbose    显示详细输出
  -f, --filter     过滤测试套件（如 realtime, export）
  -h, --help       显示帮助信息

示例:
  bash run_all.sh                    # 运行所有测试
  bash run_all.sh -v                 # 详细模式
  bash run_all.sh -f realtime        # 只运行 realtime 相关测试
```

## 测试用例说明

### M1 实时数据 API 测试

| 测试用例 | 接口 | 说明 |
|----------|------|------|
| 查询设备实时状态 - 正常 | `GET /realtime/devices/{path}` | 验证正常返回和数据格式 |
| 查询设备实时状态 - 不存在 | `GET /realtime/devices/{path}` | 验证 404 错误处理 |
| 查询组节点实时状态 - 正常 | `GET /realtime/groups/{path}` | 验证组数据和 children 结构 |
| 查询组节点 - 带分页 | `GET /realtime/groups/{path}?page=1&pageSize=10` | 验证分页参数 |
| 查询组节点 - 带深度 | `GET /realtime/groups/{path}?depth=1` | 验证深度限制 |
| 查询组节点 - 不存在 | `GET /realtime/groups/{path}` | 验证 404 错误处理 |
| 查询组节点 - 实为设备 | `GET /realtime/groups/{devicePath}` | 验证类型检查 |

### M1 导入导出 API 测试

| 测试用例 | 接口 | 说明 |
|----------|------|------|
| 导出组节点 | `GET /export/groups/{path}` | 验证导出格式 |
| 导出设备节点 | `GET /export/devices/{path}` | 验证包含 iotPoints |
| 导出不存在的组 | `GET /export/groups/{path}` | 验证 404 |
| 导出不存在的设备 | `GET /export/devices/{path}` | 验证 404 |
| 导入到根级别 | `POST /import` | 验证根节点导入 |
| 导入到组节点下 | `POST /import/groups/{path}` | 验证 namespace 重算 |
| 导入到不存在的组 | `POST /import/groups/{path}` | 验证 404 |
| 导入无效 JSON | `POST /import` | 验证 400 |
| 导入带子节点的组 | `POST /import` | 验证递归导入 |

## 添加新测试

### 1. 创建新测试文件

```bash
# 在 m1/ 目录下创建新测试
touch m1/my_new_test.sh
chmod +x m1/my_new_test.sh
```

### 2. 测试文件模板

```bash
#!/bin/bash
# =============================================================================
# 测试描述
# =============================================================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/../utils.sh"

# 测试用例
test_my_feature() {
    local test_name="我的测试"
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/my/endpoint")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    assert_http_code "$http_code" "200" "$test_name"
}

# 主函数
main() {
    start_test_suite "我的测试套件"
    
    if ! check_service_available; then
        exit 1
    fi
    
    test_my_feature
    
    end_test_suite
    exit $?
}

main "$@"
```

### 3. 注册到 run_all.sh

在 `run_all.sh` 中添加：

```bash
run_test_suite "我的测试套件" "${SCRIPT_DIR}/m1/my_new_test.sh"
```

## 工具函数参考

### HTTP 请求

```bash
# GET 请求
response=$(http_get "/path")

# POST 请求
response=$(http_post "/path" '{"key": "value"}')

# 提取状态码
http_code=$(get_http_code "$response")

# 提取响应体
body=$(get_response_body "$response")
```

### 断言函数

```bash
# HTTP 状态码断言
assert_http_code "$actual" "200" "测试名称"

# 相等断言
assert_equals "$actual" "$expected" "测试名称"

# 非空断言
assert_not_empty "$value" "测试名称"

# JSON 字段存在断言
assert_json_has_field "$json" "fieldName" "测试名称"

# 包含字符串断言
assert_contains "$haystack" "$needle" "测试名称"
```

### JSON 处理

```bash
# 检查字段是否存在
json_has_field "$json" "field"

# 获取字段值
value=$(json_get_field "$json" "field")
```

## 输出示例

```
=============================================================================
测试套件: M1 实时数据 API 测试
=============================================================================

[INFO] 检查服务可用性: http://localhost:8888/health
[PASS] 服务可用 (HTTP 200)

[INFO] 使用测试数据: 设备=f.mydevice1, 组=f

[INFO] 测试: 查询设备实时状态 - 正常情况 (设备: f.mydevice1)
[PASS] 查询设备实时状态 - 正常情况 - HTTP 状态码 (HTTP 200)
[PASS] 查询设备实时状态 - 正常情况 - 响应包含 data 字段
[PASS] 查询设备实时状态 - 正常情况 - 包含 timestamp
...

-----------------------------------------------------------------------------
测试结果: 通过 15 | 失败 0 | 跳过 0
-----------------------------------------------------------------------------
```

## 故障排除

### 服务不可用

```
[FAIL] 服务不可用 (HTTP 000)
```

**解决**: 确保 Gateway 服务已启动 (`make run-gateway`)

### 设备/组不存在

```
[FAIL] 查询设备实时状态 - 正常情况 - HTTP 状态码 (Expected HTTP 200, got HTTP 404)
```

**解决**: 通过 UI 或 API 创建测试用的设备和组节点，或修改 `config.sh` 中的测试路径

### jq 命令未找到

```
bash: jq: command not found
```

**解决**: 安装 jq

```bash
# macOS
brew install jq

# Ubuntu/Debian
sudo apt-get install jq
```
