#!/bin/bash
# =============================================================================
# 测试配置文件
# =============================================================================

# API 基础配置
export API_BASE_URL="${API_BASE_URL:-http://localhost:8070}"
export API_VERSION="v1"
export API_PREFIX="${API_BASE_URL}/api/${API_VERSION}"

# M1 模块 API
export M1_API="${API_PREFIX}/m1"

# 认证配置（如果需要 JWT token）
export AUTH_TOKEN="${AUTH_TOKEN:-}"

# 测试数据
export TEST_DEVICE_PATH="f.mydevice1"
export TEST_GROUP_PATH="f"

# 输出控制
export VERBOSE="${VERBOSE:-false}"
export COLOR_OUTPUT="${COLOR_OUTPUT:-true}"

# 颜色定义
if [ "$COLOR_OUTPUT" = "true" ]; then
    export RED='\033[0;31m'
    export GREEN='\033[0;32m'
    export YELLOW='\033[1;33m'
    export BLUE='\033[0;34m'
    export NC='\033[0m' # No Color
else
    export RED=''
    export GREEN=''
    export YELLOW=''
    export BLUE=''
    export NC=''
fi
