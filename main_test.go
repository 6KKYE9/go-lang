package main

import (
	"testing"
)

// evalSrc 在干净环境里跑一段源码并返回字符串结果，测试用。
func evalSrc(t *testing.T, src string) string {
	t.Helper()
	e := newEnv(nil)
	v, err := run(src, e)
	if err != nil {
		t.Fatalf("求值出错: %v | 源码: %s", err, src)
	}
	return valueString(v)
}

func TestArithmetic(t *testing.T) {
	cases := map[string]string{
		"1 + 2 * 3":     "7",
		"(1 + 2) * 3":   "9",
		"10 / 4":        "2.5",
		"10 % 3":        "1",
		"-5 + 2":        "-3",
		"2 == 2 && 3>1": "true",
		"!(1==2)":       "true",
	}
	for src, want := range cases {
		if got := evalSrc(t, src); got != want {
			t.Errorf("%s = %s，期望 %s", src, got, want)
		}
	}
}

func TestLetAndVar(t *testing.T) {
	src := `
	let x = 10;
	let y = x * 2;
	y + 5
	`
	if got := evalSrc(t, src); got != "25" {
		t.Errorf("变量作用域失败: %s", got)
	}
}

func TestStringConcat(t *testing.T) {
	if got := evalSrc(t, `"go" + "-" + "lang"`); got != "go-lang" {
		t.Errorf("字符串拼接失败: %s", got)
	}
	if got := evalSrc(t, `len("你好go")`); got != "4" {
		t.Errorf("len 失败: %s", got)
	}
}

func TestIfExpr(t *testing.T) {
	src := `
	let n = 7;
	if n > 5 { 100 } else { 0 }
	`
	if got := evalSrc(t, src); got != "100" {
		t.Errorf("if 失败: %s", got)
	}
}

func TestLambdaAndClosure(t *testing.T) {
	// 闭包：外层变量被捕获
	src := `
	let makeAdder = fn(x) -> fn(y) -> x + y;
	let add10 = makeAdder(10);
	add10(5)
	`
	if got := evalSrc(t, src); got != "15" {
		t.Errorf("闭包失败: %s", got)
	}
}

func TestRecursion(t *testing.T) {
	// 递归阶乘，验证函数递归调用自身
	src := `
	let fact = fn(n) -> if n <= 1 { 1 } else { n * fact(n - 1) };
	fact(5)
	`
	if got := evalSrc(t, src); got != "120" {
		t.Errorf("递归失败: %s", got)
	}
}

func TestHigherOrder(t *testing.T) {
	// 把函数当参数传：实现 map 式调用
	src := `
	let apply = fn(f, v) -> f(v);
	let double = fn(x) -> x * 2;
	apply(double, 21)
	`
	if got := evalSrc(t, src); got != "42" {
		t.Errorf("高阶函数失败: %s", got)
	}
}

func TestWhileLoop(t *testing.T) {
	src := `
	let i = 0;
	let sum = 0;
	while i < 5 {
		sum = sum + i;
		i = i + 1;
	}
	sum
	`
	if got := evalSrc(t, src); got != "10" {
		t.Errorf("while 失败: %s", got)
	}
}

func TestBuiltin(t *testing.T) {
	if got := evalSrc(t, `sqrt(16)`); got != "4" {
		t.Errorf("sqrt 失败: %s", got)
	}
	if got := evalSrc(t, `pow(2, 10)`); got != "1024" {
		t.Errorf("pow 失败: %s", got)
	}
	if got := evalSrc(t, `int(3.9)`); got != "3" {
		t.Errorf("int 失败: %s", got)
	}
}

func TestErrorDivisionByZero(t *testing.T) {
	e := newEnv(nil)
	_, err := run("1 / 0", e)
	if err == nil {
		t.Fatal("除以 0 应当报错")
	}
}

func TestErrorUndefined(t *testing.T) {
	e := newEnv(nil)
	_, err := run("x + 1", e)
	if err == nil {
		t.Fatal("未定义变量应当报错")
	}
}

func TestLexerNumbers(t *testing.T) {
	l := newLexer("3.14 + 42")
	toks := []token{}
	for {
		tk := l.scan()
		toks = append(toks, tk)
		if tk.kind == tEOF {
			break
		}
	}
	if toks[0].kind != tFloat || toks[0].val != "3.14" {
		t.Errorf("浮点解析失败: %+v", toks[0])
	}
	if toks[2].kind != tInt || toks[2].val != "42" {
		t.Errorf("整数解析失败: %+v", toks[2])
	}
}
