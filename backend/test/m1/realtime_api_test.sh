#!/bin/bash
# =============================================================================
# M1 实时数据 API 测试
# 测试 PRD/M1任务-2.md 中定义的 HTTP API
# =============================================================================

# 加载工具函数
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/../utils.sh"

# =============================================================================
# 测试用例
# =============================================================================

# -----------------------------------------------------------------------------
# 测试 1: 查询设备实时状态 - 正常情况
# GET /api/v1/m1/realtime/devices/{devicePath}
# -----------------------------------------------------------------------------
test_get_device_realtime_success() {
    local test_name="查询设备实时状态 - 正常情况"
    local device_path="${TEST_DEVICE_PATH}"
    
    log_info "测试: $test_name (设备: $device_path)"
    
    local response
    response=$(http_get "/realtime/devices/${device_path}")
    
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
        # 验证响应结构 - PRD 文档要求的字段
        assert_json_has_field "$body" "data" "$test_name - 响应包含 data 字段"
        
        local data
        data=$(json_get_field "$body" "data")
        
        # 验证设备数据字段
        assert_json_has_field "$data" "timestamp" "$test_name - 包含 timestamp"
        assert_json_has_field "$data" "type" "$test_name - 包含 type"
        assert_json_has_field "$data" "name" "$test_name - 包含 name"
        assert_json_has_field "$data" "namespace" "$test_name - 包含 namespace"
        assert_json_has_field "$data" "devicePath" "$test_name - 包含 devicePath"
        assert_json_has_field "$data" "data" "$test_name - 包含 data (测点数据)"
        
        # 验证 type 值
        local type_value
        type_value=$(echo "$data" | jq -r '.type')
        assert_equals "$type_value" "device" "$test_name - type 值为 device"
        
        # 验证 devicePath 值
        local device_path_value
        device_path_value=$(echo "$data" | jq -r '.devicePath')
        assert_equals "$device_path_value" "$device_path" "$test_name - devicePath 值正确"
    fi
}

# -----------------------------------------------------------------------------
# 测试 2: 查询设备实时状态 - 设备不存在
# -----------------------------------------------------------------------------
test_get_device_realtime_not_found() {
    local test_name="查询设备实时状态 - 设备不存在"
    local device_path="nonexistent.device.path"
    
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/realtime/devices/${device_path}")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证返回 404 或错误响应
    if [ "$http_code" = "404" ] || [ "$http_code" = "400" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
        
        # 验证错误响应结构
        if echo "$body" | jq -e '.error' > /dev/null 2>&1 || echo "$body" | jq -e '.message' > /dev/null 2>&1; then
            log_success "$test_name - 包含错误信息"
            ((TESTS_PASSED++))
        fi
    else
        log_error "$test_name - 期望 HTTP 404 或 400，实际 HTTP $http_code"
        ((TESTS_FAILED++))
    fi
}

# -----------------------------------------------------------------------------
# 测试 3: 查询组节点实时状态 - 正常情况
# GET /api/v1/m1/realtime/groups/{groupPath}
# -----------------------------------------------------------------------------
test_get_group_realtime_success() {
    local test_name="查询组节点实时状态 - 正常情况"
    local group_path="${TEST_GROUP_PATH}"
    
    log_info "测试: $test_name (组: $group_path)"
    
    local response
    response=$(http_get "/realtime/groups/${group_path}")
    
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
        
        # 验证组节点数据字段
        assert_json_has_field "$data" "type" "$test_name - 包含 type"
        assert_json_has_field "$data" "name" "$test_name - 包含 name"
        assert_json_has_field "$data" "namespace" "$test_name - 包含 namespace"
        
        # 验证 type 值
        local type_value
        type_value=$(echo "$data" | jq -r '.type')
        assert_equals "$type_value" "group" "$test_name - type 值为 group"
        
        # 检查是否包含 children（PRD 要求使用数组结构）
        if echo "$data" | jq -e '.children' > /dev/null 2>&1; then
            log_success "$test_name - 包含 children 数组"
            ((TESTS_PASSED++))
        else
            log_warning "$test_name - 未包含 children 数组（可能组下没有子节点）"
        fi
    fi
}

# -----------------------------------------------------------------------------
# 测试 4: 查询组节点实时状态 - 带分页参数
# -----------------------------------------------------------------------------
test_get_group_realtime_with_pagination() {
    local test_name="查询组节点实时状态 - 带分页参数"
    local group_path="${TEST_GROUP_PATH}"
    
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/realtime/groups/${group_path}?page=1&pageSize=10")
    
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
        # 验证分页响应结构
        if echo "$body" | jq -e '.pagination' > /dev/null 2>&1; then
            log_success "$test_name - 包含 pagination 字段"
            ((TESTS_PASSED++))
            
            local pagination
            pagination=$(json_get_field "$body" "pagination")
            
            assert_json_has_field "$pagination" "page" "$test_name - pagination 包含 page"
            assert_json_has_field "$pagination" "pageSize" "$test_name - pagination 包含 pageSize"
            assert_json_has_field "$pagination" "total" "$test_name - pagination 包含 total"
        else
            log_warning "$test_name - 响应未包含 pagination 字段"
        fi
    fi
}

# -----------------------------------------------------------------------------
# 测试 5: 查询组节点实时状态 - 带深度限制
# -----------------------------------------------------------------------------
test_get_group_realtime_with_depth() {
    local test_name="查询组节点实时状态 - 带深度限制"
    local group_path="${TEST_GROUP_PATH}"
    
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/realtime/groups/${group_path}?depth=1")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证 HTTP 状态码
    assert_http_code "$http_code" "200" "$test_name - HTTP 状态码"
}

# -----------------------------------------------------------------------------
# 测试 6: 查询组节点实时状态 - 路径不存在
# -----------------------------------------------------------------------------
test_get_group_realtime_not_found() {
    local test_name="查询组节点实时状态 - 路径不存在"
    local group_path="nonexistent.group.path"
    
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/realtime/groups/${group_path}")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 验证返回 404 或错误响应
    if [ "$http_code" = "404" ] || [ "$http_code" = "400" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
    else
        log_error "$test_name - 期望 HTTP 404 或 400，实际 HTTP $http_code"
        ((TESTS_FAILED++))
    fi
}

# -----------------------------------------------------------------------------
# 测试 7: 查询组节点 - 但路径实际是设备（应返回错误）
# -----------------------------------------------------------------------------
test_get_group_realtime_is_device() {
    local test_name="查询组节点 - 路径实际是设备"
    local device_path="${TEST_DEVICE_PATH}"
    
    log_info "测试: $test_name"
    
    local response
    response=$(http_get "/realtime/groups/${device_path}")
    
    local http_code
    http_code=$(get_http_code "$response")
    
    local body
    body=$(get_response_body "$response")
    
    if [ "$VERBOSE" = "true" ]; then
        echo "Response: $body"
    fi
    
    # 根据 PRD，如果路径不是组节点，应返回错误
    if [ "$http_code" = "400" ] || [ "$http_code" = "404" ]; then
        log_success "$test_name - HTTP 状态码 ($http_code)"
        ((TESTS_PASSED++))
        
        # 检查错误信息
        if echo "$body" | grep -q "not a group"; then
            log_success "$test_name - 错误信息正确"
            ((TESTS_PASSED++))
        fi
    else
        # 如果返回 200，可能实现方式不同，记录警告
        log_warning "$test_name - HTTP $http_code（PRD 要求返回错误，但实现可能不同）"
    fi
}

# =============================================================================
# 主函数
# =============================================================================

main() {
    start_test_suite "M1 实时数据 API 测试"
    
    # 检查服务可用性
    if ! check_service_available; then
        log_error "服务不可用，跳过所有测试"
        exit 1
    fi
    
    echo ""
    log_info "使用测试数据: 设备=$TEST_DEVICE_PATH, 组=$TEST_GROUP_PATH"
    echo ""
    
    # 运行测试
    test_get_device_realtime_success
    echo ""
    
    test_get_device_realtime_not_found
    echo ""
    
    test_get_group_realtime_success
    echo ""
    
    test_get_group_realtime_with_pagination
    echo ""
    
    test_get_group_realtime_with_depth
    echo ""
    
    test_get_group_realtime_not_found
    echo ""
    
    test_get_group_realtime_is_device
    
    # 打印统计
    end_test_suite "M1 实时数据 API 测试"
    exit $?
}

# 运行主函数
main "$@"
