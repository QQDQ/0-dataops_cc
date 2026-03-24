#!/bin/bash
# =============================================================================
# 运行所有测试
# =============================================================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo ""
echo "============================================================================="
echo -e "${BLUE}EMQX DataOps - API 测试套件${NC}"
echo "============================================================================="
echo ""

# 记录总体统计
TOTAL_SUITES=0
SUITES_PASSED=0
SUITES_FAILED=0

# 运行单个测试套件
run_test_suite() {
    local suite_name="$1"
    local suite_script="$2"
    
    echo -e "${BLUE}运行测试套件: $suite_name${NC}"
    echo ""
    
    if [ -f "$suite_script" ]; then
        bash "$suite_script"
        local exit_code=$?
        
        ((TOTAL_SUITES++))
        if [ $exit_code -eq 0 ]; then
            ((SUITES_PASSED++))
        else
            ((SUITES_FAILED++))
        fi
        
        return $exit_code
    else
        echo -e "${YELLOW}测试套件不存在: $suite_script${NC}"
        return 1
    fi
}

# 解析命令行参数
VERBOSE="${VERBOSE:-false}"
TEST_FILTER=""

while [[ $# -gt 0 ]]; do
    case $1 in
        -v|--verbose)
            export VERBOSE=true
            shift
            ;;
        -f|--filter)
            TEST_FILTER="$2"
            shift 2
            ;;
        -h|--help)
            echo "用法: $0 [选项]"
            echo ""
            echo "选项:"
            echo "  -v, --verbose    显示详细输出"
            echo "  -f, --filter     过滤测试套件（如 realtime, export）"
            echo "  -h, --help       显示帮助信息"
            echo ""
            echo "示例:"
            echo "  $0                    # 运行所有测试"
            echo "  $0 -v                 # 详细模式"
            echo "  $0 -f realtime        # 只运行 realtime 相关测试"
            exit 0
            ;;
        *)
            echo -e "${RED}未知选项: $1${NC}"
            exit 1
            ;;
    esac
done

# M1 模块测试
if [ -z "$TEST_FILTER" ] || [[ "realtime" == *"$TEST_FILTER"* ]]; then
    run_test_suite "M1 实时数据 API" "${SCRIPT_DIR}/m1/realtime_api_test.sh"
    echo ""
fi

if [ -z "$TEST_FILTER" ] || [[ "export import" == *"$TEST_FILTER"* ]]; then
    run_test_suite "M1 导入导出 API" "${SCRIPT_DIR}/m1/export_import_api_test.sh"
    echo ""
fi

# 总结
echo "============================================================================="
echo -e "${BLUE}测试总结${NC}"
echo "============================================================================="
echo ""
echo -e "测试套件: ${GREEN}通过 $SUITES_PASSED${NC} / ${BLUE}总计 $TOTAL_SUITES${NC}"

if [ $SUITES_FAILED -gt 0 ]; then
    echo -e "${RED}失败套件: $SUITES_FAILED${NC}"
    exit 1
else
    echo -e "${GREEN}所有测试套件通过！${NC}"
    exit 0
fi
