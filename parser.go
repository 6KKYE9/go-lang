package main

import (
	"fmt"
	"strconv"
	"strings"
)

// parser 递归下降解析。报错带位置，方便用户定位。
type parser struct {
	lex  *lexer
	toks []token
	cur  int
}

func newParser(s string) *parser {
	l := newLexer(s)
	var toks []token
	for {
		t := l.scan()
		toks = append(toks, t)
		if t.kind == tEOF {
			break
		}
	}
	return &parser{lex: l, toks: toks}
}

func (p *parser) peek() token { return p.toks[p.cur] }
func (p *parser) advance() token {
	t := p.toks[p.cur]
	if p.cur < len(p.toks)-1 {
		p.cur++
	}
	return t
}

// expect 期望下一个是给定字符串的运算符/标识符，否则报错。
func (p *parser) expect(val string) (token, error) {
	t := p.peek()
	if t.kind == tOp && t.val == val || (val == "IDENT" && t.kind == tIdent) || (val == "}" && t.kind == tOp && t.val == "}") {
		return p.advance(), nil
	}
	return t, fmt.Errorf("第 %d 行：期望 %q，却看到 %q", t.pos, val, t.val)
}

// parse 解析成语句列表（程序顶层）。
func (p *parser) parse() ([]stmt, error) {
	var stmts []stmt
	for p.peek().kind != tEOF {
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
	}
	return stmts, nil
}

func (p *parser) parseStmt() (stmt, error) {
	t := p.peek()
	switch {
	case t.kind == tIdent && t.val == "let":
		return p.parseLet()
	case t.kind == tIdent && t.val == "return":
		p.advance()
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &returnStmt{p: t.pos, val: e}, nil
	case t.kind == tIdent && t.val == "if":
		return p.parseIfStmt()
	case t.kind == tIdent && t.val == "while":
		return p.parseWhile()
	case t.kind == tIdent:
		// 可能是赋值语句：name = expr（注意先吃掉 name 再看后面的 =）
		if p.toks[p.cur+1].kind == tOp && p.toks[p.cur+1].val == "=" {
			p.advance() // 吃掉 name
			p.advance() // 吃掉 =
			v, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if p.peek().kind == tOp && p.peek().val == ";" {
				p.advance()
			}
			return &assignStmt{p: t.pos, name: t.val, val: v}, nil
		}
		fallthrough
	default:
		// 表达式语句，结尾可能有分号，吃掉它不强制。
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind == tOp && p.peek().val == ";" {
			p.advance()
		}
		return &exprStmt{p: t.pos, e: e}, nil
	}
}

func (p *parser) parseLet() (stmt, error) {
	t := p.advance() // let
	name := p.advance()
	if name.kind != tIdent {
		return nil, fmt.Errorf("第 %d 行：let 后面要跟变量名", name.pos)
	}
	if p.peek().kind != tOp || p.peek().val != "=" {
		return nil, fmt.Errorf("第 %d 行：let 缺少 =", t.pos)
	}
	p.advance()
	v, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tOp && p.peek().val == ";" {
		p.advance()
	}
	return &letStmt{p: t.pos, name: name.val, val: v}, nil
}

func (p *parser) parseIfStmt() (stmt, error) {
	t := p.advance() // if
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	thenB, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var elseB *block
	if p.peek().kind == tIdent && p.peek().val == "else" {
		p.advance()
		// else 后面可能是 if（else if）或块
		if p.peek().kind == tIdent && p.peek().val == "if" {
			s, err := p.parseIfStmt()
			if err != nil {
				return nil, err
			}
			elseB = &block{p: s.pos(), stmts: []stmt{s}}
		} else {
			b, err := p.parseBlock()
			if err != nil {
				return nil, err
			}
			elseB = b
		}
	}
	return &ifStmt{p: t.pos, cond: cond, thenB: thenB, elseB: elseB}, nil
}

func (p *parser) parseWhile() (stmt, error) {
	t := p.advance() // while
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &whileStmt{p: t.pos, cond: cond, body: body}, nil
}

func (p *parser) parseBlock() (*block, error) {
	t := p.peek()
	if t.kind != tOp || t.val != "{" {
		return nil, fmt.Errorf("第 %d 行：期望 { 开始代码块", t.pos)
	}
	p.advance()
	var stmts []stmt
	for p.peek().kind != tEOF && !(p.peek().kind == tOp && p.peek().val == "}") {
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
	}
	if p.peek().kind == tEOF {
		return nil, fmt.Errorf("第 %d 行：代码块缺少 }", t.pos)
	}
	p.advance() // }
	return &block{p: t.pos, stmts: stmts}, nil
}

// parseExpr 解析表达式，处理运算符优先级。
func (p *parser) parseExpr() (expr, error) {
	return p.parseTernary()
}

// 这里直接走二元优先级链， ternary 暂时省略，避免复杂度。
func (p *parser) parseTernary() (expr, error) {
	if p.peek().kind == tIdent && p.peek().val == "if" {
		return p.parseIfExpr()
	}
	return p.parseOr()
}

// if 表达式：if cond { ... } else { ... }，整体是一个值。
func (p *parser) parseIfExpr() (expr, error) {
	t := p.advance() // if
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	thenB, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var elseB stmt
	if p.peek().kind == tIdent && p.peek().val == "else" {
		p.advance()
		if p.peek().kind == tIdent && p.peek().val == "if" {
			s, err := p.parseIfExpr()
			if err != nil {
				return nil, err
			}
			elseB = s
		} else {
			b, err := p.parseBlock()
			if err != nil {
				return nil, err
			}
			elseB = b
		}
	}
	return &ifExpr{p: t.pos, cond: cond, thenB: thenB, elseB: elseB}, nil
}

func (p *parser) parseOr() (expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tOp && p.peek().val == "||" {
		op := p.advance().val
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &binary{p: left.pos(), op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseAnd() (expr, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tOp && p.peek().val == "&&" {
		op := p.advance().val
		right, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		left = &binary{p: left.pos(), op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseEquality() (expr, error) {
	left, err := p.parseCompare()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tOp && (p.peek().val == "==" || p.peek().val == "!=") {
		op := p.advance().val
		right, err := p.parseCompare()
		if err != nil {
			return nil, err
		}
		left = &binary{p: left.pos(), op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseCompare() (expr, error) {
	left, err := p.parseAdd()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tOp && (p.peek().val == "<" || p.peek().val == ">" || p.peek().val == "<=" || p.peek().val == ">=") {
		op := p.advance().val
		right, err := p.parseAdd()
		if err != nil {
			return nil, err
		}
		left = &binary{p: left.pos(), op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseAdd() (expr, error) {
	left, err := p.parseMul()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tOp && (p.peek().val == "+" || p.peek().val == "-") {
		op := p.advance().val
		right, err := p.parseMul()
		if err != nil {
			return nil, err
		}
		left = &binary{p: left.pos(), op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseMul() (expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tOp && (p.peek().val == "*" || p.peek().val == "/" || p.peek().val == "%") {
		op := p.advance().val
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &binary{p: left.pos(), op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseUnary() (expr, error) {
	if p.peek().kind == tOp && (p.peek().val == "-" || p.peek().val == "!") {
		op := p.advance().val
		e, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &unary{p: e.pos(), op: op, expr: e}, nil
	}
	return p.parseCall()
}

// 调用或原子，处理 fn 字面量和后缀 ( ) 调用。
func (p *parser) parseCall() (expr, error) {
	callee, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tOp && p.peek().val == "(" {
		p.advance()
		var args []expr
		if !(p.peek().kind == tOp && p.peek().val == ")") {
			for {
				a, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				args = append(args, a)
				if p.peek().kind == tOp && p.peek().val == "," {
					p.advance()
					continue
				}
				break
			}
		}
		if p.peek().kind != tOp || p.peek().val != ")" {
			return nil, fmt.Errorf("第 %d 行：函数调用缺少 )", p.peek().pos)
		}
		p.advance()
		callee = &call{p: callee.pos(), callee: callee, args: args}
	}
	return callee, nil
}

func (p *parser) parsePrimary() (expr, error) {
	t := p.peek()
	switch {
	case t.kind == tInt:
		p.advance()
		v, err := strconv.ParseInt(t.val, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行：整数越界 %s", t.pos, t.val)
		}
		return &intLit{p: t.pos, val: v}, nil
	case t.kind == tFloat:
		p.advance()
		v, err := strconv.ParseFloat(t.val, 64)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行：浮点越界 %s", t.pos, t.val)
		}
		return &floatLit{p: t.pos, val: v}, nil
	case t.kind == tStr:
		p.advance()
		return &strLit{p: t.pos, val: t.val}, nil
	case t.kind == tIdent:
		switch t.val {
		case "true", "false":
			p.advance()
			return &boolLit{p: t.pos, val: t.val == "true"}, nil
		case "fn":
			return p.parseLambda()
		}
		p.advance()
		return &ident{p: t.pos, name: t.val}, nil
	case t.kind == tOp && t.val == "(":
		// 括号表达式
		p.advance()
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tOp || p.peek().val != ")" {
			return nil, fmt.Errorf("第 %d 行：缺少 )", p.peek().pos)
		}
		p.advance()
		return e, nil
	default:
		return nil, fmt.Errorf("第 %d 行：无法解析 %q", t.pos, t.val)
	}
}

// 解析闭包： fn (a, b) -> expr   或   fn (a) { ... }
func (p *parser) parseLambda() (expr, error) {
	t := p.advance() // fn
	if p.peek().kind != tOp || p.peek().val != "(" {
		return nil, fmt.Errorf("第 %d 行：fn 后期望 (", t.pos)
	}
	p.advance()
	var params []string
	if !(p.peek().kind == tOp && p.peek().val == ")") {
		for {
			name := p.advance()
			if name.kind != tIdent {
				return nil, fmt.Errorf("第 %d 行：参数名无效", name.pos)
			}
			params = append(params, name.val)
			if p.peek().kind == tOp && p.peek().val == "," {
				p.advance()
				continue
			}
			break
		}
	}
	if p.peek().kind != tOp || p.peek().val != ")" {
		return nil, fmt.Errorf("第 %d 行：参数列表缺少 )", p.peek().pos)
	}
	p.advance()
	var body stmt
	if p.peek().kind == tOp && p.peek().val == "->" {
		p.advance()
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		body = &exprStmt{p: e.pos(), e: e}
	} else if p.peek().kind == tOp && p.peek().val == "{" {
		b, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		body = b
	} else {
		return nil, fmt.Errorf("第 %d 行：fn 后期望 -> 或 {", p.peek().pos)
	}
	return &lambda{p: t.pos, params: params, body: body}, nil
}

// exprString 把表达式转成可读串，主要给错误/调试用。
func exprString(e expr) string {
	switch v := e.(type) {
	case *intLit:
		return fmt.Sprintf("%d", v.val)
	case *strLit:
		return strconv.Quote(v.val)
	case *ident:
		return v.name
	case *binary:
		return strings.Join([]string{exprString(v.left), v.op, exprString(v.right)}, " ")
	}
	return "?"
}
