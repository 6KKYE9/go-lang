package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// 运行期的值。用 interface{} 包一层，区分类型靠类型断言。
type value interface{}

type lInt int64
type lFloat float64
type lStr string
type lBool bool

// lFunc 是用户定义函数/闭包，带上定义时的环境形成闭包。
type lFunc struct {
	params []string
	body   stmt
	env    *env
}

// lBuiltin 是内置函数（用 Go 实现）。
type lBuiltin struct {
	fn func(args []value) (value, error)
}

// env 是变量作用域链，外层 nil 表示全局。
type env struct {
	vars  map[string]value
	outer *env
}

func newEnv(outer *env) *env {
	return &env{vars: map[string]value{}, outer: outer}
}

func (e *env) get(name string) (value, bool) {
	if e == nil {
		return nil, false
	}
	if v, ok := e.vars[name]; ok {
		return v, true
	}
	return e.outer.get(name)
}

func (e *env) set(name string, v value) {
	e.vars[name] = v
}

// assign 沿作用域链找到已存在的变量并覆盖（用于块内重新赋值）。
func (e *env) assign(name string, v value) {
	if _, ok := e.vars[name]; ok {
		e.vars[name] = v
		return
	}
	if e.outer != nil {
		e.outer.assign(name, v)
		return
	}
	e.vars[name] = v
}

// evalError 是求值期间返回的错误，带位置信息。
type evalError struct {
	msg string
}

func (e *evalError) Error() string { return e.msg }

func newErr(format string, a ...interface{}) *evalError {
	return &evalError{msg: fmt.Sprintf(format, a...)}
}

// evalProgram 跑顶层语句序列，返回最后一个表达式的值。
func evalProgram(stmts []stmt, e *env) (value, error) {
	var last value = lInt(0)
	for _, s := range stmts {
		v, err := evalStmt(s, e)
		if err != nil {
			return nil, err
		}
		if _, ok := s.(*returnStmt); ok {
			return v, nil
		}
		last = v
	}
	return last, nil
}

func evalStmt(s stmt, e *env) (value, error) {
	switch st := s.(type) {
	case *letStmt:
		v, err := evalExpr(st.val, e)
		if err != nil {
			return nil, err
		}
		e.set(st.name, v)
		return v, nil
	case *assignStmt:
		v, err := evalExpr(st.val, e)
		if err != nil {
			return nil, err
		}
		// 找到最近的外层作用域里已有的同名变量就覆盖它，否则在当前层新建
		if _, ok := e.get(st.name); ok {
			e.assign(st.name, v)
		} else {
			e.set(st.name, v)
		}
		return v, nil
	case *exprStmt:
		return evalExpr(st.e, e)
	case *returnStmt:
		v, err := evalExpr(st.val, e)
		if err != nil {
			return nil, err
		}
		return v, &returnSignal{v: v}
	case *block:
		return evalBlock(st, newEnv(e))
	case *ifStmt:
		cond, err := evalExpr(st.cond, e)
		if err != nil {
			return nil, err
		}
		if isTruthy(cond) {
			return evalBlock(st.thenB, newEnv(e))
		}
		if st.elseB != nil {
			return evalBlock(st.elseB, newEnv(e))
		}
		return lInt(0), nil
	case *whileStmt:
		for {
			cond, err := evalExpr(st.cond, e)
			if err != nil {
				return nil, err
			}
			if !isTruthy(cond) {
				break
			}
			if _, err := evalBlock(st.body, newEnv(e)); err != nil {
				if _, ok := err.(*returnSignal); ok {
					return nil, err
				}
				if _, ok := err.(*breakSignal); ok {
					break
				}
				return nil, err
			}
		}
		return lInt(0), nil
	}
	return nil, newErr("未知语句")
}

// returnSignal / breakSignal 用 panic-free 的方式穿越调用栈。
type returnSignal struct{ v value }
type breakSignal struct{}

func (r *returnSignal) Error() string { return "return" }
func (b *breakSignal) Error() string  { return "break" }

func evalBlock(b *block, e *env) (value, error) {
	var last value = lInt(0)
	for _, st := range b.stmts {
		v, err := evalStmt(st, e)
		if err != nil {
			return nil, err
		}
		last = v
	}
	return last, nil
}

func evalExpr(n expr, e *env) (value, error) {
	switch ex := n.(type) {
	case *intLit:
		return lInt(ex.val), nil
	case *floatLit:
		return lFloat(ex.val), nil
	case *strLit:
		return lStr(ex.val), nil
	case *boolLit:
		return lBool(ex.val), nil
	case *ident:
		v, ok := e.get(ex.name)
		if !ok {
			// 可能是内置函数名
			if b, ok := builtins[ex.name]; ok {
				return b, nil
			}
			return nil, newErr("第 %d 行：未定义变量 %s", ex.pos(), ex.name)
		}
		return v, nil
	case *unary:
		v, err := evalExpr(ex.expr, e)
		if err != nil {
			return nil, err
		}
		return evalUnary(ex.op, v, ex.pos())
	case *binary:
		return evalBinary(ex, e)
	case *call:
		return evalCall(ex, e)
	case *lambda:
		return &lFunc{params: ex.params, body: ex.body, env: e}, nil
	case *ifExpr:
		cond, err := evalExpr(ex.cond, e)
		if err != nil {
			return nil, err
		}
		if isTruthy(cond) {
			return evalStmt(ex.thenB, newEnv(e))
		}
		return evalStmt(ex.elseB, newEnv(e))
	}
	return nil, newErr("未知表达式")
}

func evalUnary(op string, v value, pos int) (value, error) {
	switch op {
	case "-":
		switch x := v.(type) {
		case lInt:
			return -x, nil
		case lFloat:
			return -x, nil
		}
		return nil, newErr("第 %d 行：负号只能用于数字", pos)
	case "!":
		return lBool(!isTruthy(v)), nil
	}
	return nil, newErr("未知一元运算 %s", op)
}

// 数字统一成 float64 方便运算，保持精度。
func toFloat(v value) float64 {
	switch x := v.(type) {
	case lInt:
		return float64(x)
	case lFloat:
		return float64(x)
	}
	return 0
}

func isTruthy(v value) bool {
	switch x := v.(type) {
	case lInt:
		return x != 0
	case lFloat:
		return x != 0
	case lStr:
		return x != ""
	case lBool:
		return bool(x)
	case nil:
		return false
	}
	return true
}

func evalBinary(b *binary, e *env) (value, error) {
	// 短路逻辑运算
	if b.op == "&&" || b.op == "||" {
		lv, err := evalExpr(b.left, e)
		if err != nil {
			return nil, err
		}
		if b.op == "&&" && !isTruthy(lv) {
			return lv, nil
		}
		if b.op == "||" && isTruthy(lv) {
			return lv, nil
		}
		rv, err := evalExpr(b.right, e)
		if err != nil {
			return nil, err
		}
		return rv, nil
	}

	lv, err := evalExpr(b.left, e)
	if err != nil {
		return nil, err
	}
	rv, err := evalExpr(b.right, e)
	if err != nil {
		return nil, err
	}

	switch b.op {
	case "+":
		// 字符串拼接优先
		if ls, ok := lv.(lStr); ok {
			return ls + lStr(fmt.Sprint(rv)), nil
		}
		if rs, ok := rv.(lStr); ok {
			return lStr(fmt.Sprint(lv)) + rs, nil
		}
		return lFloat(toFloat(lv) + toFloat(rv)), nil
	case "-":
		return lFloat(toFloat(lv) - toFloat(rv)), nil
	case "*":
		return lFloat(toFloat(lv) * toFloat(rv)), nil
	case "/":
		if toFloat(rv) == 0 {
			return nil, newErr("第 %d 行：除以 0", b.pos())
		}
		return lFloat(toFloat(lv) / toFloat(rv)), nil
	case "%":
		a, ok1 := lv.(lInt)
		c, ok2 := rv.(lInt)
		if !ok1 || !ok2 {
			return nil, newErr("第 %d 行：取模只支持整数", b.pos())
		}
		if c == 0 {
			return nil, newErr("第 %d 行：取模除以 0", b.pos())
		}
		return lInt(int64(a) % int64(c)), nil
	case "==", "!=", "<", ">", "<=", ">=":
		return evalCompare(b.op, lv, rv), nil
	}
	return nil, newErr("未知运算符 %s", b.op)
}

func evalCompare(op string, lv, rv value) value {
	// 数字比较
	if _, ok := lv.(lInt); ok {
		if _, ok := rv.(lInt); ok {
			a, b := toFloat(lv), toFloat(rv)
			return lBool(cmpNum(op, a, b))
		}
	}
	if _, ok := lv.(lFloat); ok {
		a, b := toFloat(lv), toFloat(rv)
		return lBool(cmpNum(op, a, b))
	}
	if _, ok := rv.(lFloat); ok {
		a, b := toFloat(lv), toFloat(rv)
		return lBool(cmpNum(op, a, b))
	}
	// 字符串比较
	if ls, ok := lv.(lStr); ok {
		if rs, ok := rv.(lStr); ok {
			return lBool(cmpStr(op, string(ls), string(rs)))
		}
	}
	// 布尔比较
	a, b := isTruthy(lv), isTruthy(rv)
	switch op {
	case "==":
		return lBool(a == b)
	case "!=":
		return lBool(a != b)
	}
	return lBool(false)
}

func cmpNum(op string, a, b float64) bool {
	switch op {
	case "==":
		return a == b
	case "!=":
		return a != b
	case "<":
		return a < b
	case ">":
		return a > b
	case "<=":
		return a <= b
	case ">=":
		return a >= b
	}
	return false
}

func cmpStr(op, a, b string) bool {
	switch op {
	case "==":
		return a == b
	case "!=":
		return a != b
	case "<":
		return a < b
	case ">":
		return a > b
	case "<=":
		return a <= b
	case ">=":
		return a >= b
	}
	return false
}

func evalCall(c *call, e *env) (value, error) {
	// 先求被调用者，可能是标识符（含内置）或 lambda 表达式
	callee, err := evalExpr(c.callee, e)
	if err != nil {
		return nil, err
	}
	if b, ok := callee.(*lBuiltin); ok {
		var args []value
		for _, a := range c.args {
			v, err := evalExpr(a, e)
			if err != nil {
				return nil, err
			}
			args = append(args, v)
		}
		return b.fn(args)
	}
	fn, ok := callee.(*lFunc)
	if !ok {
		return nil, newErr("第 %d 行：不是可调用的东西", c.pos())
	}
	if len(fn.params) != len(c.args) {
		return nil, newErr("第 %d 行：参数数量不匹配，要 %d 个，给了 %d 个", c.pos(), len(fn.params), len(c.args))
	}
	callEnv := newEnv(fn.env)
	for i, p := range fn.params {
		v, err := evalExpr(c.args[i], e)
		if err != nil {
			return nil, err
		}
		callEnv.set(p, v)
	}
	v, err := evalStmt(fn.body, callEnv)
	if r, ok := err.(*returnSignal); ok {
		return r.v, nil
	}
	return v, err
}

// 把值转成字符串打印。
func valueString(v value) string {
	switch x := v.(type) {
	case lInt:
		return strconv.FormatInt(int64(x), 10)
	case lFloat:
		f := float64(x)
		// 是整数值就直接显示整数串，避免 120.0 被截成 "12"
		if f == math.Trunc(f) {
			return strconv.FormatInt(int64(f), 10)
		}
		return strconv.FormatFloat(f, 'g', -1, 64)
	case lStr:
		return string(x)
	case lBool:
		if x {
			return "true"
		}
		return "false"
	case *lFunc:
		return "<函数>"
	case *lBuiltin:
		return "<内置函数>"
	case nil:
		return "nil"
	}
	return fmt.Sprintf("%v", v)
}

// builtins 内置函数表，eval 时通过名字取到。
var builtins map[string]*lBuiltin

func init() {
	builtins = map[string]*lBuiltin{
		"print":   {fn: func(a []value) (value, error) { fmt.Println(joinArgs(a)); return lInt(0), nil }},
		"println": {fn: func(a []value) (value, error) { fmt.Println(joinArgs(a)); return lInt(0), nil }},
		"len": {fn: func(a []value) (value, error) {
			if len(a) != 1 {
				return nil, newErr("len 需要 1 个参数")
			}
			if s, ok := a[0].(lStr); ok {
				return lInt(int64(len([]rune(string(s))))), nil
			}
			return nil, newErr("len 只支持字符串")
		}},
		"int": {fn: func(a []value) (value, error) {
			if len(a) != 1 {
				return nil, newErr("int 需要 1 个参数")
			}
			return lInt(int64(toFloat(a[0]))), nil
		}},
		"float": {fn: func(a []value) (value, error) {
			if len(a) != 1 {
				return nil, newErr("float 需要 1 个参数")
			}
			return lFloat(toFloat(a[0])), nil
		}},
		"sqrt": {fn: func(a []value) (value, error) {
			if len(a) != 1 {
				return nil, newErr("sqrt 需要 1 个参数")
			}
			return lFloat(math.Sqrt(toFloat(a[0]))), nil
		}},
		"pow": {fn: func(a []value) (value, error) {
			if len(a) != 2 {
				return nil, newErr("pow 需要 2 个参数")
			}
			return lFloat(math.Pow(toFloat(a[0]), toFloat(a[1]))), nil
		}},
		"str": {fn: func(a []value) (value, error) {
			return lStr(joinArgs(a)), nil
		}},
	}
}

func joinArgs(a []value) string {
	parts := make([]string, len(a))
	for i, v := range a {
		parts[i] = valueString(v)
	}
	return strings.Join(parts, " ")
}
