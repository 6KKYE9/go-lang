package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// run 编译并执行一段源码，返回最后一个表达式的值。
func run(src string, e *env) (value, error) {
	p := newParser(src)
	stmts, err := p.parse()
	if err != nil {
		return nil, err
	}
	return evalProgram(stmts, e)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		repl()
		return
	}
	if args[0] == "-e" && len(args) > 1 {
		e := newEnv(nil)
		v, err := run(args[1], e)
		if err != nil {
			fmt.Println("错误：", err)
			os.Exit(1)
		}
		fmt.Println(valueString(v))
		return
	}
	// 当作脚本文件执行
	data, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println("读文件失败：", err)
		os.Exit(1)
	}
	e := newEnv(nil)
	if _, err := run(string(data), e); err != nil {
		fmt.Println("错误：", err)
		os.Exit(1)
	}
}

// repl 交互式循环，输入 exit 退出。
func repl() {
	e := newEnv(nil)
	fmt.Println("go-lang REPL，输入 exit 退出")
	sc := bufio.NewScanner(os.Stdin)
	var buf []string
	const maxBufLines = 200 // 多行语句不能无限攒下去，超过就清掉重来
	for {
		fmt.Print("> ")
		if !sc.Scan() {
			break
		}
		line := strings.TrimSpace(sc.Text())
		if line == "exit" {
			break
		}
		if line == "" {
			continue
		}
		// 多行：没遇到能独立求值的语句就继续累积。简单起见按分号/大括号判断。
		if len(buf) >= maxBufLines {
			fmt.Println("（输入太长，清空重来）")
			buf = nil
			continue
		}
		buf = append(buf, line)
		src := strings.Join(buf, "\n")
		p := newParser(src)
		if _, err := p.parse(); err != nil {
			// 可能还没输完（比如开了 { 没闭），继续攒
			if strings.Contains(err.Error(), "}") || !strings.HasSuffix(src, "{") {
				// 解析明显失败，直接试跑这行
			}
			// 没有配对括号时继续等待
			if !balanced(src) {
				continue
			}
		}
		v, err := run(src, e)
		if err != nil {
			if balanced(src) {
				fmt.Println("错误：", err)
			}
			// 没配对就继续攒
			if !balanced(src) {
				continue
			}
			buf = nil
			continue
		}
		fmt.Println(valueString(v))
		buf = nil
	}
}

// balanced 粗略判断括号是否配对，用于 REPL 多行收集。
func balanced(s string) bool {
	depth := 0
	for _, r := range s {
		switch r {
		case '{', '(', '[':
			depth++
		case '}', ')', ']':
			depth--
		}
		if depth < 0 {
			return true // 失衡也当结束，让解析器报错
		}
	}
	return depth <= 0
}
