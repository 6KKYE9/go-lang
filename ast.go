package main

// 下面是 AST 节点。所有节点都带个 pos 方便报错时定位。

type node interface{ pos() int }

type expr interface{ node }

type stmt interface{ node }

type intLit struct {
	p   int
	val int64
}

func (i *intLit) pos() int { return i.p }

type floatLit struct {
	p   int
	val float64
}

func (f *floatLit) pos() int { return f.p }

type strLit struct {
	p   int
	val string
}

func (s *strLit) pos() int { return s.p }

type ident struct {
	p    int
	name string
}

func (i *ident) pos() int { return i.p }

type boolLit struct {
	p   int
	val bool
}

func (b *boolLit) pos() int { return b.p }

// 二元运算：+-*/% 以及比较和逻辑。
type binary struct {
	p     int
	op    string
	left  expr
	right expr
}

func (b *binary) pos() int { return b.p }

type unary struct {
	p    int
	op   string
	expr expr
}

func (u *unary) pos() int { return u.p }

// 函数调用或内置函数调用。
type call struct {
	p      int
	callee expr
	args   []expr
}

func (c *call) pos() int { return c.p }

// 闭包字面量：fn (a, b) -> expr，支持块体。
type lambda struct {
	p      int
	params []string
	body   stmt
}

func (l *lambda) pos() int { return l.p }

type ifExpr struct {
	p     int
	cond  expr
	thenB stmt
	elseB stmt
}

func (i *ifExpr) pos() int { return i.p }

// --- 语句 ---

type exprStmt struct {
	p int
	e expr
}

func (e *exprStmt) pos() int { return e.p }

type letStmt struct {
	p    int
	name string
	val  expr
}

func (l *letStmt) pos() int { return l.p }

// assignStmt 是块内的重新赋值：name = expr。
type assignStmt struct {
	p    int
	name string
	val  expr
}

func (a *assignStmt) pos() int { return a.p }

type returnStmt struct {
	p   int
	val expr
}

func (r *returnStmt) pos() int { return r.p }

// 代码块：一组语句，最后一个表达式的值作为块的值。
type block struct {
	p     int
	stmts []stmt
}

func (b *block) pos() int { return b.p }

type ifStmt struct {
	p     int
	cond  expr
	thenB *block
	elseB *block
}

func (i *ifStmt) pos() int { return i.p }

// while 循环。
type whileStmt struct {
	p    int
	cond expr
	body *block
}

func (w *whileStmt) pos() int { return w.p }
