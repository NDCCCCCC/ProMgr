package dsl

import (
	"fmt"
	"strings"
)

// 保留词：不能作为字段名（D-02）。
var reservedWords = map[string]bool{
	"and": true, "or": true, "in": true, "not": true, "contains": true,
	"true": true, "false": true,
}

func isKeyword(v string) bool { return reservedWords[v] }

// Parser 是手写递归下降 parser。
//
// 文法见 README.md（D-01）：
//
//	or_expr  = and_expr ( "or" and_expr )*
//	and_expr = primary  ( "and" primary )*
//	primary  = "(" or_expr ")" | comparison
//	comparison = field op value
//
// 出错策略：首个错误即停（不复原不贪婪匹配）—— MVP 简单可测，多错误场景留给 v2。
type Parser struct {
	lex  *Lexer
	curr Token
	err  *CompileError
}

// NewParser 构造 Parser 并预读首个 token。
func NewParser(expr string) *Parser {
	p := &Parser{lex: NewLexer(expr)}
	p.advance()
	return p
}

// Parse 解析整条表达式，返回 AST 或首个 *CompileError。
func (p *Parser) Parse() (*AST, error) {
	if p.curr.Kind == TkEOF {
		return &AST{}, nil
	}
	root := p.parseOr()
	if p.err != nil {
		return nil, p.err
	}
	if p.curr.Kind != TkEOF {
		p.errorf(p.curr, "表达式末尾有多余内容「%s」", p.curr.Value)
		return nil, p.err
	}
	ast := &AST{Root: root}
	ast.Clauses = flattenLeaves(root)
	return ast, nil
}

func (p *Parser) advance() {
	if p.err != nil {
		return
	}
	p.curr = p.lex.Next()
	if p.curr.Kind == TkError && p.err == nil {
		p.errorf(p.curr, "无法识别的字符「%s」", p.curr.Value)
	}
}

func (p *Parser) parseOr() Condition {
	left := p.parseAnd()
	if p.err != nil {
		return Condition{}
	}
	children := []Condition{left}
	for p.curr.Kind == TkIdent && p.curr.Value == "or" {
		p.advance()
		children = append(children, p.parseAnd())
		if p.err != nil {
			return Condition{}
		}
	}
	if len(children) == 1 {
		return left
	}
	return Condition{Kind: CondOr, Children: children}
}

func (p *Parser) parseAnd() Condition {
	left := p.parsePrimary()
	if p.err != nil {
		return Condition{}
	}
	children := []Condition{left}
	for p.curr.Kind == TkIdent && p.curr.Value == "and" {
		p.advance()
		children = append(children, p.parsePrimary())
		if p.err != nil {
			return Condition{}
		}
	}
	if len(children) == 1 {
		return left
	}
	return Condition{Kind: CondAnd, Children: children}
}

func (p *Parser) parsePrimary() Condition {
	if p.err != nil {
		return Condition{}
	}
	if p.curr.Kind == TkLParen {
		p.advance()
		inner := p.parseOr()
		if p.err != nil {
			return Condition{}
		}
		if p.curr.Kind != TkRParen {
			p.errorf(p.curr, "括号未闭合，缺少「)」")
			return Condition{}
		}
		p.advance()
		return inner
	}
	return p.parseComparison()
}

func (p *Parser) parseComparison() Condition {
	if p.err != nil {
		return Condition{}
	}
	fieldTok := p.curr
	if fieldTok.Kind != TkIdent {
		p.errorf(fieldTok, "应为字段名，得到「%s」", tokDisplay(fieldTok))
		return Condition{}
	}
	if isKeyword(fieldTok.Value) {
		p.errorf(fieldTok, "连接词「%s」不能作为字段名", fieldTok.Value)
		return Condition{}
	}
	field, ok := lookupField(fieldTok.Value)
	if !ok {
		p.errorfUnknownField(fieldTok)
		return Condition{}
	}
	p.advance()
	op := p.parseOp()
	if p.err != nil {
		return Condition{}
	}
	if !opAllowed(field, op) {
		p.errorf(fieldTok, "字段「%s」不支持操作符「%s」（可用：%s）",
			field.Display, op, joinOps(field.Ops))
		return Condition{}
	}
	val := p.parseValue(field, op)
	if p.err != nil {
		return Condition{}
	}
	return Condition{Kind: CondLeaf, Clause: WhereClause{
		Column: field.Code, Op: op, Value: val, Original: fieldTok.Value,
	}}
}

// parseOp 解析操作符。符号 op 走 TkOp；in / not in / contains 走 TkIdent。
func (p *Parser) parseOp() string {
	tok := p.curr
	switch tok.Kind {
	case TkOp:
		p.advance()
		return tok.Value
	case TkIdent:
		switch tok.Value {
		case "in":
			p.advance()
			return "in"
		case "contains":
			p.advance()
			return "contains"
		case "not":
			p.advance()
			if p.curr.Kind == TkIdent && p.curr.Value == "in" {
				p.advance()
				return "not in"
			}
			p.errorf(tok, "「not」之后只能跟「in」")
			return ""
		default:
			p.errorf(tok, "未知操作符「%s」（支持 = != < <= > >= in / not in / contains）", tok.Value)
			return ""
		}
	default:
		p.errorf(tok, "应为操作符，得到「%s」", tokDisplay(tok))
		return ""
	}
}

// parseValue 按字段类型与 op 解析值。
func (p *Parser) parseValue(field Field, op string) any {
	if op == "in" || op == "not in" {
		return p.parseList(field, op)
	}
	tok := p.curr
	v, ok := p.castScalar(field, tok)
	if !ok {
		return nil
	}
	p.advance()
	return v
}

// parseList 解析 in / not in 的括号列表，返回 []string。
//
// 每项按字段类型还原（enum → code；string → 原文；number → 原文字符串），
// 交给 GORM `IN ?` 绑定（SQLite 动态类型，"10" 与 10 等价）。
func (p *Parser) parseList(field Field, op string) []string {
	if p.curr.Kind != TkLParen {
		p.errorf(p.curr, "「%s」列表需用括号包裹，如 字段 %s (a, b)", op, op)
		return nil
	}
	p.advance()
	items := []string{}
	for {
		if p.err != nil {
			return nil
		}
		if p.curr.Kind == TkRParen {
			break
		}
		s, ok := p.castScalarStr(field, p.curr)
		if !ok {
			return nil
		}
		items = append(items, s)
		p.advance()
		if p.curr.Kind == TkComma {
			p.advance()
			continue
		}
		break
	}
	if p.curr.Kind != TkRParen {
		p.errorf(p.curr, "列表缺少右括号「)」")
		return nil
	}
	p.advance()
	if len(items) == 0 {
		p.errorf(p.curr, "「%s」列表不能为空", op)
		return nil
	}
	return items
}

// castScalar 把单个 token 按字段类型还原为 Go 原生值。
//
//	number → float64（strconv.ParseFloat）
//	bool   → true/false（支持 true/false/是/否/1/0）
//	enum   → code 字符串（先查 Alias 再查 Enum，都不在则人话报错）
//	string → 原文字符串
func (p *Parser) castScalar(field Field, tok Token) (any, bool) {
	switch field.Type {
	case "number":
		f, ok := parseNumber(tok)
		if !ok {
			p.errorf(tok, "字段「%s」需要数字，得到「%s」", field.Display, tok.Value)
			return nil, false
		}
		return f, true
	case "bool":
		b, ok := parseBool(tok)
		if !ok {
			p.errorf(tok, "字段「%s」需要布尔值（true/false/是/否），得到「%s」", field.Display, tok.Value)
			return nil, false
		}
		return b, true
	case "enum":
		s, ok := p.resolveEnum(field, tok)
		if !ok {
			return nil, false
		}
		return s, true
	default: // string
		if tok.Kind != TkIdent && tok.Kind != TkString && tok.Kind != TkOp {
			p.errorf(tok, "字段「%s」需要文本值，得到「%s」", field.Display, tokDisplay(tok))
			return nil, false
		}
		return tok.Value, true
	}
}

// castScalarStr 把 token 还原为字符串（in/not in 列表用）。
func (p *Parser) castScalarStr(field Field, tok Token) (string, bool) {
	switch field.Type {
	case "enum":
		return p.resolveEnum(field, tok)
	case "number":
		if _, ok := parseNumber(tok); !ok {
			p.errorf(tok, "字段「%s」需要数字，得到「%s」", field.Display, tok.Value)
			return "", false
		}
		return tok.Value, true
	default:
		if tok.Kind != TkIdent && tok.Kind != TkString {
			p.errorf(tok, "字段「%s」需要文本值，得到「%s」", field.Display, tokDisplay(tok))
			return "", false
		}
		return tok.Value, true
	}
}

// resolveEnum 解析枚举值：先查中文 Alias，再查 Enum code 集合，都不在则人话报错（D-05）。
func (p *Parser) resolveEnum(field Field, tok Token) (string, bool) {
	if tok.Kind != TkIdent && tok.Kind != TkString {
		p.errorf(tok, "字段「%s」需要枚举值，得到「%s」", field.Display, tokDisplay(tok))
		return "", false
	}
	raw := tok.Value
	if code, ok := field.Alias[raw]; ok {
		return code, true
	}
	for _, e := range field.Enum {
		if e == raw {
			return raw, true
		}
	}
	p.errorf(tok, "未知%s：%s；可用：%s", field.Display, raw, enumHint(field))
	return "", false
}

// enumHint 拼接枚举合法值列表（有中文 Alias 用 alias keys，否则用 Enum codes）。
func enumHint(field Field) string {
	if len(field.Alias) > 0 {
		keys := make([]string, 0, len(field.Alias))
		// 按 Enum 顺序输出对应 alias key（可读性优先）
		codeToAlias := make(map[string]string, len(field.Alias))
		for k, v := range field.Alias {
			codeToAlias[v] = k
		}
		for _, code := range field.Enum {
			if a, ok := codeToAlias[code]; ok {
				keys = append(keys, a)
			} else {
				keys = append(keys, code)
			}
		}
		return strings.Join(keys, " / ")
	}
	return strings.Join(field.Enum, " / ")
}

// parseNumber 把 token 解析为 float64。接受 TkIdent（数字字面值走 TkIdent）。
func parseNumber(tok Token) (float64, bool) {
	if tok.Kind != TkIdent && tok.Kind != TkString {
		return 0, false
	}
	var f float64
	n, err := fmt.Sscanf(tok.Value, "%g", &f)
	if err != nil || n != 1 {
		return 0, false
	}
	// 二次校验：确保整串都是数字（避免 "10abc" 被 Sscanf 部分匹配）
	for i, r := range tok.Value {
		if r == '-' && i == 0 {
			continue
		}
		if r == '.' {
			continue
		}
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	return f, true
}

// parseBool 把 token 解析为 bool。支持 true/false/是/否/1/0。
func parseBool(tok Token) (bool, bool) {
	if tok.Kind != TkIdent && tok.Kind != TkString {
		return false, false
	}
	switch tok.Value {
	case "true", "是", "1":
		return true, true
	case "false", "否", "0":
		return false, true
	default:
		return false, false
	}
}

// flattenLeaves 深度优先收集布尔树的所有叶子 WhereClause（左→右）。
//
// 用于 AST.Clauses 扁平视图（测试自省 / 日志）；OR/括号结构丢失，
// service 层正确翻译查询应遍历 AST.Root。
func flattenLeaves(c Condition) []WhereClause {
	switch c.Kind {
	case CondLeaf:
		return []WhereClause{c.Clause}
	case CondAnd, CondOr:
		out := []WhereClause{}
		for _, ch := range c.Children {
			out = append(out, flattenLeaves(ch)...)
		}
		return out
	default:
		return nil
	}
}

func joinOps(ops []string) string { return strings.Join(ops, " / ") }

func tokDisplay(t Token) string {
	if t.Value == "" {
		switch t.Kind {
		case TkEOF:
			return "<结束>"
		case TkLParen:
			return "("
		case TkRParen:
			return ")"
		case TkComma:
			return ","
		}
	}
	return t.Value
}

// errorf 记录首个错误（后续调用静默丢弃，确保返回首个可读错误）。
func (p *Parser) errorf(tok Token, format string, args ...any) {
	if p.err != nil {
		return
	}
	p.err = &CompileError{
		Line:       tok.Line,
		Column:     tok.Column,
		Snippet:    tok.Value,
		Suggestion: suggestFields(tok.Value, 3),
		Message:    fmt.Sprintf(format, args...),
	}
}

// errorfUnknownField 构造未知字段错误（建议 top-3）。
func (p *Parser) errorfUnknownField(tok Token) {
	if p.err != nil {
		return
	}
	p.err = &CompileError{
		Line:       tok.Line,
		Column:     tok.Column,
		Snippet:    tok.Value,
		Suggestion: suggestFields(tok.Value, 3),
		Message:    fmt.Sprintf("未知字段「%s」", tok.Value),
	}
}
