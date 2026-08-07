package main

import (
	"fmt"
	"testing"
)

func TestDebugLen(t *testing.T) {
	e := newEnv(nil)
	v, err := run(`len("你好go")`, e)
	fmt.Printf("len err=%v val=%v type=%T\n", err, v, v)
	// 直接看字符串字面量
	v2, err2 := run(`"你好go"`, e)
	fmt.Printf("str err=%v val=%q type=%T len=%d\n", err2, valueString(v2), v2, len([]rune(valueString(v2))))
}
