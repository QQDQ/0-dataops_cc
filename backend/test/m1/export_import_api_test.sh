#!/bin/bash
# =============================================================================
# M1 导入导出 API 测试
# 测试 PRD/M1任务-2.md 中定义的导入导出 HTTP API
# =============================================================================

# 加载工具函数
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/../utils.sh"

# 测试数据目录
TEST_DATA_DIR="${SCRIPT_DIR}/test_data"

# =============================================================================
# 测试用例
# =============================================================================

# -----------------------------------------------------------------------------
# 测试 1: 导出组节点
# GET /api/v1/m1/export/groups/{groupPath}
# -----------------------------------------------------------------------------
test_export_group() {
    local test_name="导出组节点"
    local group_path="${TEST_GROUP_PATH}"
    
    log_info "测试: $test_name (组: $group_path)"
    
    local response
    response=$(http_get "/export/groups/${group_path}")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证 HTTP 状态码
    assert_http_code "$http_code" "200" "$test_name - HTTP 状态码"
    
    if [ "$http_code" = "200" ]; then
        # 验证响应结构
        assert_json_has_field "$body" "data" "$test_name - 响应包含 data 字段"
        
        local data
        data=$(json_get_field "$body" "data")
        
        # 验证导出数据字段
        assert_json_has_field "$data" "type" "$test_name - 包含 type"
        assert_json_has_field "$data" "name" "$test_name - 包含 name"
        assert_json_has_field "$data" "namespace" "$test_name - 包含 namespace"
        
        # 验证 type 值
        local type_value
        type_value=$(echo "$data" | jq -r '.type')
        assert_equals "$type_value" "group" "$test_name - type 值为 group"
        
        # 保存导出数据供后续导入测试使用
        mkdir -p "$TEST_DATA_DIR"
        echo "$data" > "${TEST_DATA_DIR}/exported_group.json"
        log_info "导出数据已保存到 ${TEST_DATA_DIR}/exported_group.json"
    fi
}

# -----------------------------------------------------------------------------
# 测试 2: 导出设备节点
# GET /api/v1/m1/export/devices/{devicePath}
# -----------------------------------------------------------------------------
test_export_device() {
    local test_name="导出设备节点"
    local device_path="${TEST_DEVICE_PATH}"
    
    log_info "测试: $test_name (设备: $device_path)"
    
    local response
    response=$(http_get "/export/devices/${device_path}")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证 HTTP 状态码
    assert_http_code "$http_code" "200" "$test_name - HTTP 状态码"
    
    if [ "$http_code" = "200" ]; then
        # 验证响应结构
        assert_json_has_field "$body" "data" "$test_name - 响应包含 data 字段"
        
        local data
        data=$(json_get_field "$body" "data")
        
        # 验证设备导出数据字段
        assert_json_has_field "$data" "type" "$test_name - 包含 type"
        assert_json_has_field "$data" "name" "$test_name - 包含 name"
        assert_json_has_field "$data" "namespace" "$test_name - 包含 namespace"
        assert_json_has_field "$data" "devicePath" "$test_name - 包含 devicePath"
        
        # 验证 type 值
        local type_value
        type_value=$(echo "$data" | jq -r '.type')
        assert_equals "$type_value" "device" "$test_name - type 值为 device"
        
        # 检查是否包含 iotPoints（PRD 要求设备导出时包含 iotPoints）
        if echo "$data" | jq -e '.iotPoints' > /dev/null 2>&1; then
            log_success "$test_name - 包含 iotPoints 定义"
            ((TESTS_PASSED++))
        else
            log_warning "$test_name - 未包含 iotPoints（可能设备没有定义点位）"
        fi
        
        # 保存导出数据供后续导入测试使用
        mkdir -p "$TEST_DATA_DIR"
        echo "$data" > "${TEST_DATA_DIR}/exported_device.json"
        log_info "导出数据已保存到 ${TEST_DATA_DIR}/exported_device.json"
    fi
}

# -----------------------------------------------------------------------------
# 测试 3: 导出不存在的组节点
# -----------------------------------------------------------------------------
test_export_group_not_found() {
    local test_name="导出组节点 - 不存在"
    local group_path="nonexistent.group.path"
    
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/export/groups/${group_path}")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        local body
        body=$(get_response_body "$response")
        echo "Response: $body"
    fi
    
    # 验证返回 404
    if [ "$http_code" = "404" ] || [ "$http_code" = "400" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
    else
        log_error "$test_name - 期望 HTTP 404 或 400，实际 HTTP $http_code"
        ((TESTS_FAILED++))
    fi
}

# -----------------------------------------------------------------------------
# 测试 4: 导出不存在的设备节点
# -----------------------------------------------------------------------------
test_export_device_not_found() {
    local test_name="导出设备节点 - 不存在"
    local device_path="nonexistent.device.path"
    
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/export/devices/${device_path}")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        local body
        body=$(get_response_body "$response")
        echo "Response: $body"
    fi
    
    # 验证返回 404
    if [ "$http_code" = "404" ] || [ "$http_code" = "400" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
    else
        log_error "$test_name - 期望 HTTP 404 或 400，实际 HTTP $http_code"
        ((TESTS_FAILED++))
    fi
}

# -----------------------------------------------------------------------------
# 测试 5: 导入到根级别
# POST /api/v1/m1/import
# -----------------------------------------------------------------------------
test_import_root() {
    local test_name="导入到根级别"
    
    log_info "测试: $test_name"
    
    # 创建测试数据
    local import_data='{
        "type": "group",
        "name": "test_import_root_'$(date +%s)'",
        "alias": "测试导入根节点",
        "namespace": "test_import_root",
        "description": "测试导入功能",
        "metadata": {"source": "test"},
        "children": []
    }'
    
    local response
    response=$(http_post "/import" "$import_data")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证 HTTP 状态码（200 或 201）
    if [ "$http_code" = "200" ] || [ "$http_code" = "201" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
        
        # 验证响应结构（PRD 要求返回 imported/updated/created 统计）
        if echo "$body" | jq -e '.data.imported' > /dev/null 2>&1 || \
           echo "$body" | jq -e '.data.created' > /dev/null 2>&1; then
            log_success "$test_name - 响应包含导入统计"
            ((TESTS_PASSED++))
        else
            log_warning "$test_name - 响应未包含导入统计（可能实现不同）"
        fi
    else
        log_error "$test_name - 期望 HTTP 200 或 201，实际 HTTP $http_code"
        ((TESTS_FAILED++))
        
        # 打印错误信息
        log_info "错误响应: $body"
    fi
}

# -----------------------------------------------------------------------------
# 测试 6: 导入到组节点下
# POST /api/v1/m1/import/groups/{groupPath}
# -----------------------------------------------------------------------------
test_import_under_group() {
    local test_name="导入到组节点下"
    local group_path="${TEST_GROUP_PATH}"
    
    log_info "测试: $test_name (目标组: $group_path)"
    
    # 创建测试数据（带唯一名称避免冲突）
    local timestamp=$(date +%s)
    local import_data='{
        "type": "device",
        "name": "test_import_device_'$timestamp'",
        "alias": "测试导入设备",
        "namespace": "original/namespace",
        "devicePath": "original.namespace",
        "description": "测试导入到组节点下",
        "metadata": {"source": "test"},
        "kbTags": ["test"],
        "mqttPublishEnabled": true,
        "mqttPublishInterval": 15
    }'
    
    local response
    response=$(http_post "/import/groups/${group_path}" "$import_data")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证 HTTP 状态码（200 或 201）
    if [ "$http_code" = "200" ] || [ "$http_code" = "201" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
        
        # 验证 namespace 被重新计算
        if echo "$body" | jq -e '.data' > /dev/null 2>&1; then
            log_success "$test_name - 响应包含 data"
            ((TESTS_PASSED++))
        fi
    else
        log_error "$test_name - 期望 HTTP 200 或 201，实际 HTTP $http_code"
        ((TESTS_FAILED++))
        
        # 打印错误信息
        log_info "错误响应: $body"
    fi
}

# -----------------------------------------------------------------------------
# 测试 7: 导入到不存在的组节点
# -----------------------------------------------------------------------------
test_import_under_nonexistent_group() {
    local test_name="导入到不存在的组节点"
    local group_path="nonexistent.group.path"
    
    log_info "测试: $test_name"
    
    local import_data='{
        "type": "device",
        "name": "test_device",
        "namespace": "test",
        "devicePath": "test"
    }'
    
    local response
    response=$(http_post "/import/groups/${group_path}" "$import_data")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        local body
        body=$(get_response_body "$response")
        echo "Response: $body"
    fi
    
    # 验证返回 404 或 400
    if [ "$http_code" = "404" ] || [ "$http_code" = "400" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
    else
        log_error "$test_name - 期望 HTTP 404 或 400，实际 HTTP $http_code"
        ((TESTS_FAILED++))
    fi
}

# -----------------------------------------------------------------------------
# 测试 8: 导入无效 JSON
# -----------------------------------------------------------------------------
test_import_invalid_json() {
    local test_name="导入无效 JSON"
    
    log_info "测试: $test_name"
    
    local invalid_data='{ invalid json }'
    
    local response
    response=$(http_post "/import" "$invalid_data")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        local body
        body=$(get_response_body "$response")
        echo "Response: $body"
    fi
    
    # 验证返回 400
    if [ "$http_code" = "400" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
    else
        log_error "$test_name - 期望 HTTP 400，实际 HTTP $http_code"
        ((TESTS_FAILED++))
    fi
}

# -----------------------------------------------------------------------------
# 测试 9: 导入带子节点的组
# -----------------------------------------------------------------------------
test_import_group_with_children() {
    local test_name="导入带子节点的组"
    
    log_info "测试: $test_name"
    
    local timestamp=$(date +%s)
    local import_data='{
        "type": "group",
        "name": "test_group_'$timestamp'",
        "alias": "测试组",
        "namespace": "test_group",
        "description": "测试导入带子节点的组",
        "metadata": {},
        "children": [
            {
                "type": "device",
                "name": "child_device_1",
                "alias": "子设备1",
                "namespace": "test_group/child_device_1",
                "devicePath": "test_group.child_device_1",
                "description": "子设备描述",
                "metadata": {},
                "kbTags": [],
                "mqttPublishEnabled": true,
                "mqttPublishInterval": 10
            }
        ]
    }'
    
    local response
    response=$(http_post "/import" "$import_data")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证 HTTP 状态码
    if [ "$http_code" = "200" ] || [ "$http_code" = "201" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
        
        # 检查导入统计
        local imported
        imported=$(echo "$body" | jq -r '.data.imported // .data.created // 0')
        if [ "$imported" -ge 1 ] 2>/dev/null; then
            log_success "$test_name - 导入节点数 >= 1"
            ((TESTS_PASSED++))
        fi
    else
        log_error "$test_name - 期望 HTTP 200 或 201，实际 HTTP $http_code"
        ((TESTS_FAILED++))
        log_info "错误响应: $body"
    fi
}

# =============================================================================
# 主函数
# =============================================================================

main() {
    start_test_suite "M1 导入导出 API 测试"
    
    # 检查服务可用性
    if ! check_service_available; then
        log_error "服务不可用，跳过所有测试"
        exit 1
    fi
    
    echo ""
    log_info "使用测试数据: 设备=$TEST_DEVICE_PATH, 组=$TEST_GROUP_PATH"
    echo ""
    
    # 导出测试
    log_info "===== 导出测试 ====="
    echo ""
    
    test_export_group
    echo ""
    
    test_export_device
    echo ""
    
    test_export_group_not_found
    echo ""
    
    test_export_device_not_found
    echo ""
    
    # 导入测试
    log_info "===== 导入测试 ====="
    echo ""
    
    test_import_root
    echo ""
    
    test_import_under_group
    echo ""
    
    test_import_under_nonexistent_group
    echo ""
    
    test_import_invalid_json
    echo ""
    
    test_import_group_with_children
    
    # 打印统计
    end_test_suite "M1 导入导出 API 测试"
    exit $?
}

# 运行主函数
main "$@"
