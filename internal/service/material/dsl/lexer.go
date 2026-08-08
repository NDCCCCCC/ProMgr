package dsl

import (
	"fmt"
	"unicode"
)

// TokenKind 标识一类词法单元。
type TokenKind int

const (
	TkEOF TokenKind = iota
	TkIdent  // 字段名 / 关键词（and/or/in/not/contains/true/false）/ 字面值（"0603" / "10" / "量产"）
	TkString // 引号字符串 "..." / '...'
	TkOp     // = != < <= > >=（注意 in / not in / contains 走 TkIdent，由 parser 识别）
	TkLParen
	TkRParen
	TkComma
	TkError
)

// Token 是一个词法单元，携带原始文本与 1-based 行列号（错误定位用）。
type Token struct {
	Kind   TokenKind
	Value  string
	Line   int
	Column int
}

// Lexer 是手写字符级 tokenizer。
//
// 关键策略：
//   - maximal munch：先匹配双字符 op（!= / <= / >=）再回退单字符（= / < / >），
//     避免 "<" 吞掉 "<=" 的第二字符（Pitfall #1）；
//   - 标识符（TkIdent）涵盖字母 / 数字 / 下划线 / '-' / '.'，兼容中文 rune
//     （unicode.IsLetter 判中文）与枚举值 "0603" / "SOT-23" / "mass_production"。
//     "0603" 全数字也走 TkIdent，保留原文字（不转 float），由 parser 按字段类型还原；
//   - 负数前缀：ch=='-' 且下一字符是数字时并入 TkIdent（如 "-5"）。
type Lexer struct {
	src  []rune
	pos  int
	line int
	col  int
}

// NewLexer 构造 Lexer，行列号从 1 开始。
func NewLexer(src string) *Lexer {
	return &Lexer{src: []rune(src), pos: 0, line: 1, col: 1}
}

// Next 返回下一个 token 并推进位置。EOF 后重复返回 TkEOF。
func (l *Lexer) Next() Token {
	l.skipWhitespace()
	if l.pos >= len(l.src) {
		return Token{Kind: TkEOF, Line: l.line, Column: l.col}
	}
	startLine, startCol := l.line, l.col
	ch := l.src[l.pos]

	// 双字符 op（maximal munch）
	if l.pos+1 < len(l.src) {
		nx := l.src[l.pos+1]
		switch {
		case ch == '!' && nx == '=':
			l.advanceN(2)
			return Token{Kind: TkOp, Value: "!=", Line: startLine, Column: startCol}
		case ch == '<' && nx == '=':
			l.advanceN(2)
			return Token{Kind: TkOp, Value: "<=", Line: startLine, Column: startCol}
		case ch == '>' && nx == '=':
			l.advanceN(2)
			return Token{Kind: TkOp, Value: ">=", Line: startLine, Column: startCol}
		}
	}

	// 单字符 op / 括号 / 逗号
	switch ch {
	case '=':
		l.advanceN(1)
		return Token{Kind: TkOp, Value: "=", Line: startLine, Column: startCol}
	case '<':
		l.advanceN(1)
		return Token{Kind: TkOp, Value: "<", Line: startLine, Column: startCol}
	case '>':
		l.advanceN(1)
		return Token{Kind: TkOp, Value: ">", Line: startLine, Column: startCol}
	case '(':
		l.advanceN(1)
		return Token{Kind: TkLParen, Value: "(", Line: startLine, Column: startCol}
	case ')':
		l.advanceN(1)
		return Token{Kind: TkRParen, Value: ")", Line: startLine, Column: startCol}
	case ',':
		l.advanceN(1)
		return Token{Kind: TkComma, Value: ",", Line: startLine, Column: startCol}
	case '"', '\'':
		return l.lexString(ch, startLine, startCol)
	}

	// 标识符 / 字面值（含全数字枚举值与负数）
	if isIdentStart(ch, l.peek()) {
		return l.lexIdent(startLine, startCol)
	}

	// 未知字符（如裸 '!' / '@'）→ TkError，parser 拒收
	l.advanceN(1)
	return Token{Kind: TkError, Value: string(ch), Line: startLine, Column: startCol}
}

func (l *Lexer) peek() rune {
	if l.pos+1 < len(l.src) {
		return l.src[l.pos+1]
	}
	return 0
}

func (l *Lexer) advanceN(n int) {
	for i := 0; i < n && l.pos < len(l.src); i++ {
		if l.src[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.src) && unicode.IsSpace(l.src[l.pos]) {
		l.advanceN(1)
	}
}

func (l *Lexer) lexString(quote rune, line, col int) Token {
	l.advanceN(1) // consume opening quote
	var buf []rune
	for l.pos < len(l.src) && l.src[l.pos] != quote {
		if l.src[l.pos] == '\n' {
			// 字符串不跨行：报错由 parser 兜底，这里直接中断
			break
		}
		buf = append(buf, l.src[l.pos])
		l.advanceN(1)
	}
	if l.pos < len(l.src) && l.src[l.pos] == quote {
		l.advanceN(1) // consume closing quote
		return Token{Kind: TkString, Value: string(buf), Line: line, Column: col}
	}
	// 未闭合字符串
	return Token{Kind: TkError, Value: fmt.Sprintf("%c%s", quote, string(buf)), Line: line, Column: col}
}

func (l *Lexer) lexIdent(line, col int) Token {
	var buf []rune
	for l.pos < len(l.src) && isIdentCont(l.src[l.pos]) {
		buf = append(buf, l.src[l.pos])
		l.advanceN(1)
	}
	return Token{Kind: TkIdent, Value: string(buf), Line: line, Column: col}
}

// isIdentStart 判断 rune 能否作为标识符起始。
// 允许字母 / 数字 / 下划线；'-' 仅在后跟数字时作为负数起始。
func isIdentStart(ch rune, next rune) bool {
	if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' {
		return true
	}
	if ch == '-' && unicode.IsDigit(next) {
		return true
	}
	return false
}

// isIdentCont 判断 rune 能否作为标识符延续。
func isIdentCont(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '-' || ch == '.'
}
