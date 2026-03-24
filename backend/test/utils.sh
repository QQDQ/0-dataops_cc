#!/bin/bash
# =============================================================================
# 测试工具函数
# =============================================================================

# 加载配置
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/config.sh"

# 统计变量
TESTS_PASSED=0
TESTS_FAILED=0
TESTS_SKIPPED=0

# -----------------------------------------------------------------------------
# 日志函数
# -----------------------------------------------------------------------------

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[PASS]${NC} $1"
}

log_error() {
    echo -e "${RED}[FAIL]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_skip() {
    echo -e "${YELLOW}[SKIP]${NC} $1"
}

# -----------------------------------------------------------------------------
# HTTP 请求函数
# -----------------------------------------------------------------------------

# 构建请求头
build_headers() {
    local headers="-H 'Content-Type: application/json'"
    if [ -n "$AUTH_TOKEN" ]; then
        headers="$headers -H 'Authorization: Bearer $AUTH_TOKEN'"
    fi
    echo "$headers"
}

# GET 请求
http_get() {
    local url="$1"
    local full_url="${M1_API}${url}"
    
    if [ "$VERBOSE" = "true" ]; then
        log_info "GET $full_url"
    fi
    
    local response
    if [ -n "$AUTH_TOKEN" ]; then
        response=$(curl -s -w "\n%{http_code}" -X GET "$full_url" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $AUTH_TOKEN")
    else
        response=$(curl -s -w "\n%{http_code}" -X GET "$full_url" \
            -H "Content-Type: application/json")
    fi
    
    echo "$response"
}

# POST 请求
http_post() {
    local url="$1"
    local data="$2"
    local full_url="${M1_API}${url}"
    
    if [ "$VERBOSE" = "true" ]; then
        log_info "POST $full_url"
        log_info "Data: $data"
    fi
    
    local response
    if [ -n "$AUTH_TOKEN" ]; then
        response=$(curl -s -w "\n%{http_code}" -X POST "$full_url" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $AUTH_TOKEN" \
            -d "$data")
    else
        response=$(curl -s -w "\n%{http_code}" -X POST "$full_url" \
            -H "Content-Type: application/json" \
            -d "$data")
    fi
    
    echo "$response"
}

# -----------------------------------------------------------------------------
# 响应解析函数
# -----------------------------------------------------------------------------

# 从响应中提取 HTTP 状态码
get_http_code() {
    local response="$1"
    echo "$response" | tail -n1
}

# 从响应中提取 JSON 体
get_response_body() {
    local response="$1"
    echo "$response" | sed '$d'
}

# 检查 JSON 字段是否存在
json_has_field() {
    local json="$1"
    local field="$2"
    echo "$json" | jq -e ".$field" > /dev/null 2>&1
}

# 获取 JSON 字段值
json_get_field() {
    local json="$1"
    local field="$2"
    echo "$json" | jq -r ".$field"
}

# -----------------------------------------------------------------------------
# 断言函数
# -----------------------------------------------------------------------------

# 断言 HTTP 状态码
assert_http_code() {
    local actual="$1"
    local expected="$2"
    local test_name="$3"
    
    if [ "$actual" = "$expected" ]; then
        log_success "$test_name (HTTP $actual)"
        ((TESTS_PASSED++))
        return 0
    else
        log_error "$test_name (Expected HTTP $expected, got HTTP $actual)"
        ((TESTS_FAILED++))
        return 1
    fi
}

# 断言相等
assert_equals() {
    local actual="$1"
    local expected="$2"
    local test_name="$3"
    
    if [ "$actual" = "$expected" ]; then
        log_success "$test_name"
        ((TESTS_PASSED++))
        return 0
    else
        log_error "$test_name (Expected: '$expected', Actual: '$actual')"
        ((TESTS_FAILED++))
        return 1
    fi
}

# 断言不为空
assert_not_empty() {
    local value="$1"
    local test_name="$2"
    
    if [ -n "$value" ] && [ "$value" != "null" ]; then
        log_success "$test_name"
        ((TESTS_PASSED++))
        return 0
    else
        log_error "$test_name (Value is empty or null)"
        ((TESTS_FAILED++))
        return 1
    fi
}

# 断言 JSON 字段存在
assert_json_has_field() {
    local json="$1"
    local field="$2"
    local test_name="$3"
    
    if json_has_field "$json" "$field"; then
        log_success "$test_name"
        ((TESTS_PASSED++))
        return 0
    else
        log_error "$test_name (Field '$field' not found)"
        ((TESTS_FAILED++))
        return 1
    fi
}

# 断言包含字符串
assert_contains() {
    local haystack="$1"
    local needle="$2"
    local test_name="$3"
    
    if echo "$haystack" | grep -q "$needle"; then
        log_success "$test_name"
        ((TESTS_PASSED++))
        return 0
    else
        log_error "$test_name (String '$needle' not found)"
        ((TESTS_FAILED++))
        return 1
    fi
}

# -----------------------------------------------------------------------------
# 测试套件函数
# -----------------------------------------------------------------------------

# 开始测试套件
start_test_suite() {
    local suite_name="$1"
    echo ""
    echo "============================================================================="
    echo -e "${BLUE}测试套件: $suite_name${NC}"
    echo "============================================================================="
    echo ""
}

# 结束测试套件并打印统计
end_test_suite() {
    local suite_name="$1"
    echo ""
    echo "-----------------------------------------------------------------------------"
    echo -e "测试结果: ${GREEN}通过 $TESTS_PASSED${NC} | ${RED}失败 $TESTS_FAILED${NC} | ${YELLOW}跳过 $TESTS_SKIPPED${NC}"
    echo "-----------------------------------------------------------------------------"
    
    # 返回失败数量作为退出码
    return $TESTS_FAILED
}

# 检查服务是否可用
check_service_available() {
    local url="${API_BASE_URL}/health"
    local response
    
    log_info "检查服务可用性: $url"
    
    response=$(curl -s -o /dev/null -w "%{http_code}" "$url" 2>/dev/null)
    
    if [ "$response" = "200" ] || [ "$response" = "404" ]; then
        log_success "服务可用 (HTTP $response)"
        return 0
    else
        log_error "服务不可用 (HTTP $response)"
        log_warning "请确保 Gateway 服务已启动: make run-gateway"
        return 1
    fi
}

# 跳过测试
skip_test() {
    local test_name="$1"
    local reason="$2"
    log_skip "$test_name ($reason)"
    ((TESTS_SKIPPED++))
}
