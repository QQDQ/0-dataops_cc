package main

import (
	"fmt"
	"regexp"
)

func main() {
	alias := "测试设备"
	
	// 使用 \p{Han}
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_\-\p{Han}]+$`, alias)
	fmt.Printf("使用\\p{Han}: matched=%v\n", matched)
	
	// 测试字符范围
	for _, r := range alias {
		fmt.Printf("char: %c, unicode: U+%04X\n", r, r)
	}
}
