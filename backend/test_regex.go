package main

import (
	"fmt"
	"regexp"
)

func main() {
	alias := "测试设备"
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_\-\u4E00-\u9FFF]+$`, alias)
	fmt.Printf("alias: %s\n", alias)
	fmt.Printf("matched: %v\n", matched)
	
	// 测试每个字符的Unicode
	for _, r := range alias {
		fmt.Printf("char: %c, unicode: U+%04X\n", r, r)
	}
}
