package dsl

import (
	"fmt"
	"strings"
)

// WhereClause 是一条类型化的比较条件（D-03）。
//
// Column **仅**来自 FieldMeta 白名单（parser 解析 field 时查表得到 Code），
// 绝非用户原文 —— 这是 T-DSL 缓解的核心：列名不可能被注入。
// Value 是 Go 原生类型（string/float64/bool/[]string），由 service 层用 GORM
// 参数化查询 `q.Where(col+" op ?", value)` 绑定，永不字符串拼接 SQL。
type WhereClause struct {
	Column   string
	Op       string
	Value    any
	Original string // 用户原文的字段显示名（错误信息与日志用）
}

// CondKind 标识布尔树节点类型。
type CondKind int

const (
	CondLeaf CondKind = iota // 叶子：一条 WhereClause
	CondAnd                  // 合取：Children 全部成立
	CondOr                   // 析取：Children 任一成立
)

// Condition 是过滤表达式的布尔树节点。
//
// 顶层 Root 通常是 CondAnd（多个比较合取）或 CondLeaf（单个比较）。
// 括号分组产生 CondOr/CondAnd 子树。service 层递归翻译为参数化 GORM WHERE。
type Condition struct {
	Kind     CondKind
	Clause   WhereClause // Kind == CondLeaf 时有效
	Children []Condition // Kind == CondAnd/CondOr 时有效
}

// AST 是 Compile 的产物。
//
// Clauses 是全部叶子 WhereClause 的扁平列表（左→右），用于简单自省与测试断言。
// 注意：Clauses 丢失了布尔结构（OR/括号）；要保留语义地翻译查询必须用 Root。
type AST struct {
	Root    Condition
	Clauses []WhereClause
}

// CompileError 是带位置信息的语法错误（D-02）。
//
// Error() 输出人话：含行/列号、出错片段、最近 top-3 合法字段建议，便于前端直接展示。
type CompileError struct {
	Line       int
	Column     int
	Snippet    string
	Suggestion []string
	Message    string
}

// Error 实现 error。含行号 + 片段 + top-3 建议（若有）。
func (e *CompileError) Error() string {
	return formatCompileError(e)
}

// formatCompileError 输出人话错误：行/列号 + 出错片段 + top-3 建议（D-02）。
//
// 前端可直接展示，例如：
//
//	DSL 语法错误（第 1 行第 1 列）：未知字段「阻」。最近合法字段：阻值 / 容值 / 电压
//	DSL 语法错误（第 1 行第 11 列）：未知生命周期：abc；可用：量产 / NRND / LTB / EOL
func formatCompileError(e *CompileError) string {
	if e == nil {
		return "DSL 语法错误"
	}
	prefix := "DSL 语法错误"
	if e.Line > 0 || e.Column > 0 {
		prefix = fmt.Sprintf("DSL 语法错误（第 %d 行第 %d 列）", e.Line, e.Column)
	}
	msg := e.Message
	// 若消息未含出错片段，则前置片段便于用户定位
	if e.Snippet != "" && !strings.Contains(msg, e.Snippet) {
		msg = "「" + e.Snippet + "」" + msg
	}
	if len(e.Suggestion) > 0 {
		return prefix + "：" + msg + "。最近合法字段：" + strings.Join(e.Suggestion, " / ")
	}
	return prefix + "：" + msg
}

// Compile 把表达式字符串编译为 AST（D-04 入口）。
//
// 空 expr 返回空 AST + nil error（service 层据此跳过 WHERE）。
// 语法错误返回 *CompileError（不 panic）。
func Compile(expr string) (*AST, error) {
	if expr == "" {
		return &AST{}, nil
	}
	return NewParser(expr).Parse()
}
