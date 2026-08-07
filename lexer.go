package main

import (
	"unicode"
)

// token 类型用一个字符串常量表意，够用且好调试。
type tokKind string

const (
	tEOF   tokKind = "EOF"
	tIdent tokKind = "IDENT"
	tInt   tokKind = "INT"
	tFloat tokKind = "FLOAT"
	tStr   tokKind = "STR"
	tOp    tokKind = "OP" // 运算符和分隔符
)

type token struct {
	kind tokKind
	val  string
	pos  int
}

// lexer 把源码切成一个个 token。
type lexer struct {
	src []rune
	off int
	pos int
}

func newLexer(s string) *lexer {
	return &lexer{src: []rune(s), pos: 1}
}

func (l *lexer) peek() rune {
	if l.off >= len(l.src) {
		return 0
	}
	return l.src[l.off]
}

func (l *lexer) peekAt(n int) rune {
	if l.off+n >= len(l.src) {
		return 0
	}
	return l.src[l.off+n]
}

func (l *lexer) next() rune {
	r := l.peek()
	if r != 0 {
		// l.src 是 []rune，off 按字符推进，不是字节宽度
		l.off++
		l.pos++
	}
	return r
}

func isIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// scan 取下一个 token，遇到空白和注释跳过（# 到行尾）。
func (l *lexer) scan() token {
	for {
		r := l.peek()
		if r == 0 {
			return token{kind: tEOF, pos: l.pos}
		}
		if unicode.IsSpace(r) {
			l.next()
			continue
		}
		if r == '#' {
			for l.peek() != '\n' && l.peek() != 0 {
				l.next()
			}
			continue
		}
		break
	}

	start := l.pos
	r := l.peek()
	switch {
	case unicode.IsDigit(r) || (r == '.' && unicode.IsDigit(l.peekAt(1))):
		return l.scanNumber(start)
	case unicode.IsLetter(r) || r == '_':
		return l.scanIdent(start)
	case r == '"':
		return l.scanString(start)
	default:
		return l.scanOp(start)
	}
}

func (l *lexer) scanNumber(start int) token {
	var buf []rune
	dot := false
	for {
		r := l.peek()
		if unicode.IsDigit(r) {
			buf = append(buf, l.next())
		} else if r == '.' && !dot {
			dot = true
			buf = append(buf, l.next())
		} else {
			break
		}
	}
	kind := tInt
	if dot {
		kind = tFloat
	}
	return token{kind: kind, val: string(buf), pos: start}
}

func (l *lexer) scanIdent(start int) token {
	var buf []rune
	for isIdentRune(l.peek()) {
		buf = append(buf, l.next())
	}
	return token{kind: tIdent, val: string(buf), pos: start}
}

func (l *lexer) scanString(start int) token {
	l.next() // 吃掉开头的 "
	var buf []rune
	for {
		r := l.peek()
		if r == 0 {
			break
		}
		if r == '"' {
			l.next()
			break
		}
		if r == '\\' {
			l.next()
			esc := l.next()
			switch esc {
			case 'n':
				buf = append(buf, '\n')
			case 't':
				buf = append(buf, '\t')
			case '"':
				buf = append(buf, '"')
			case '\\':
				buf = append(buf, '\\')
			default:
				buf = append(buf, esc)
			}
			continue
		}
		buf = append(buf, l.next())
	}
	return token{kind: tStr, val: string(buf), pos: start}
}

// 单字符或多字符运算符/分隔符。
func (l *lexer) scanOp(start int) token {
	r := l.next()
	two := string(r) + string(l.peek())
	switch two {
	case "==", "!=", "<=", ">=", "&&", "||", "->":
		l.next()
		return token{kind: tOp, val: two, pos: start}
	}
	return token{kind: tOp, val: string(r), pos: start}
}
