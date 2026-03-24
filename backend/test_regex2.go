package main

import (
	"fmt"
	"regexp"
)

func main() {
	alias := "测试设备"
	
	// 方法1: \u 转义 (当前使用的,失败)
	matched1, _ := regexp.MatchString(`^[a-zA-Z0-9_\-\u4E00-\u9FFF]+$`, alias)
	fmt.Printf("方法1 (\\u转义): matched=%v\n", matched1)
	
	// 方法2: \x 转义
	matched2, _ := regexp.MatchString(`^[a-zA-Z0-9_\-\x{4E00}-\x{9FFF}]+$`, alias)
	fmt.Printf("方法2 (\\x转义): matched=%v\n", matched2)
	
	// 方法3: Unicode property (推荐)
	matched3, _ := regexp.MatchString(`^[a-zA-Z0-9_\-\p{Han}]+$`, alias)
	fmt.Printf("方法3 (\\p{Han}): matched=%v\n", matched3)
	
	// 方法4: 直接写中文范围
	matched4, _ := regexp.MatchString(`^[a-zA-Z0-9_\-一-龥]+$`, alias)
	fmt.Printf("方法4 (中文范围): matched=%v\n", matched4)
}
