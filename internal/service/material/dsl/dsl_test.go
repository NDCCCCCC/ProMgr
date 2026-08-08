package dsl

import (
	"reflect"
	"testing"
)

// TestTranslate_AllOperators 验证 8 种操作符各产 1 条 WhereClause，Column 解析为
// schema 列名（白名单），Value 类型正确（float64/string/bool/[]string）。
func TestTranslate_AllOperators(t *testing.T) {
	cases := []struct {
		name string
		expr string
		want WhereClause
	}{
		{"less than", "阻值<10", WhereClause{Column: "resistance", Op: "<", Value: float64(10), Original: "阻值"}},
		{"equal enum", "封装=0603", WhereClause{Column: "package", Op: "=", Value: "0603", Original: "封装"}},
		{"in list", "封装 in (0603,0805)", WhereClause{Column: "package", Op: "in", Value: []string{"0603", "0805"}, Original: "封装"}},
		{"not in list", "封装 not in (0402)", WhereClause{Column: "package", Op: "not in", Value: []string{"0402"}, Original: "封装"}},
		{"contains", "编码 contains ABC", WhereClause{Column: "code", Op: "contains", Value: "ABC", Original: "编码"}},
		{"greater equal", "阻值>=100", WhereClause{Column: "resistance", Op: ">=", Value: float64(100), Original: "阻值"}},
		{"bool equal true", "AVL=true", WhereClause{Column: "is_avl", Op: "=", Value: true, Original: "AVL"}},
		{"lifecycle not eol", "lifecycle!=eol", WhereClause{Column: "lifecycle", Op: "!=", Value: "eol", Original: "lifecycle"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ast, err := Compile(c.expr)
			if err != nil {
				t.Fatalf("Compile(%q) unexpected error: %v", c.expr, err)
			}
			if len(ast.Clauses) != 1 {
				t.Fatalf("expected 1 clause, got %d: %+v", len(ast.Clauses), ast.Clauses)
			}
			got := ast.Clauses[0]
			if got.Column != c.want.Column || got.Op != c.want.Op || got.Original != c.want.Original {
				t.Errorf("clause meta = {%s %s %s}, want {%s %s %s}",
					got.Column, got.Op, got.Original, c.want.Column, c.want.Op, c.want.Original)
			}
			if !reflect.DeepEqual(got.Value, c.want.Value) {
				t.Errorf("clause value = %#v (%T), want %#v (%T)", got.Value, got.Value, c.want.Value, c.want.Value)
			}
		})
	}
}

// TestCompileError_HumanReadable 验证未知字段与未知枚举值均返 *CompileError，
// Error() 含出错片段 + 建议；lifecycle 错值含中文枚举提示。
func TestCompileError_HumanReadable(t *testing.T) {
	t.Run("unknown field suggests", func(t *testing.T) {
		_, err := Compile("阻=1")
		ce, ok := err.(*CompileError)
		if !ok {
			t.Fatalf("expected *CompileError, got %T: %v", err, err)
		}
		msg := ce.Error()
		if !contains(msg, "阻") {
			t.Errorf("Error() should contain snippet「阻」, got: %s", msg)
		}
		joined := msg
		for _, s := range ce.Suggestion {
			joined += " " + s
		}
		if !contains(joined, "阻值") {
			t.Errorf("suggestion should contain「阻值」, suggestions=%v msg=%s", ce.Suggestion, msg)
		}
	})

	t.Run("unknown lifecycle enum", func(t *testing.T) {
		_, err := Compile("lifecycle=abc")
		ce, ok := err.(*CompileError)
		if !ok {
			t.Fatalf("expected *CompileError, got %T: %v", err, err)
		}
		for _, want := range []string{"abc", "量产", "NRND", "LTB", "EOL"} {
			if !contains(ce.Message, want) {
				t.Errorf("Message should contain %q, got: %s", want, ce.Message)
			}
		}
	})
}

// TestFieldMeta_LifecycleAndAVL 验证中文/英文双 key 映射、lifecycle 枚举 4 态 + Alias、AVL 类型。
func TestFieldMeta_LifecycleAndAVL(t *testing.T) {
	zh, okZh := lookupField("生命周期")
	en, okEn := lookupField("lifecycle")
	if !okZh || !okEn {
		t.Fatalf("lifecycle 双 key 均应命中: zh=%v en=%v", okZh, okEn)
	}
	if zh.Code != "lifecycle" || en.Code != "lifecycle" || zh.Code != en.Code {
		t.Errorf("双 key 应解析到同一 Code: zh=%s en=%s", zh.Code, en.Code)
	}
	wantEnum := []string{"mass_production", "nrnd", "ltb", "eol"}
	if !reflect.DeepEqual(zh.Enum, wantEnum) {
		t.Errorf("lifecycle.Enum = %v, want %v", zh.Enum, wantEnum)
	}
	for _, a := range []struct{ k, v string }{{"量产", "mass_production"}, {"NRND", "nrnd"}, {"LTB", "ltb"}, {"EOL", "eol"}} {
		if got := zh.Alias[a.k]; got != a.v {
			t.Errorf("lifecycle.Alias[%q] = %q, want %q", a.k, got, a.v)
		}
	}
	avl, ok := lookupField("AVL")
	if !ok || avl.Code != "is_avl" {
		t.Fatalf("AVL 应映射到 is_avl, got ok=%v %+v", ok, avl)
	}
	if avl.Type != "bool" {
		t.Errorf("AVL.Type = %q, want bool", avl.Type)
	}
}

// TestGroup_Parens 验证括号 + or 解析无错，Clauses 数 ≥ 3。
func TestGroup_Parens(t *testing.T) {
	ast, err := Compile("(封装=0603 or 封装=0805) and 阻值<10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ast.Clauses) < 3 {
		t.Errorf("expected ≥3 clauses (group flattened), got %d: %+v", len(ast.Clauses), ast.Clauses)
	}
}

// TestBadSyntax_Continuity 验证连接词开头 / 双 op / 未闭合括号均返 *CompileError 不 panic。
func TestBadSyntax_Continuity(t *testing.T) {
	bad := []string{
		"and 封装=0603",  // 连接词开头
		"封装==0603",     // 双 op（= 后跟 =）
		"(封装=0603",     // 未闭合括号
	}
	for _, expr := range bad {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Compile(%q) panicked: %v", expr, r)
				}
			}()
			_, err := Compile(expr)
			if err == nil {
				t.Errorf("Compile(%q) expected error, got nil", expr)
			}
		}()
	}
}

// TestEmptyExpr 验证空表达式返空 AST + nil error。
func TestEmptyExpr(t *testing.T) {
	ast, err := Compile("")
	if err != nil {
		t.Fatalf("Compile(\"\") unexpected error: %v", err)
	}
	if ast == nil || len(ast.Clauses) != 0 {
		t.Errorf("Compile(\"\") should return empty AST, got %+v err=%v", ast, err)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	rs := []rune(s)
	rsub := []rune(sub)
	if len(rsub) == 0 {
		return 0
	}
	for i := 0; i+len(rsub) <= len(rs); i++ {
		match := true
		for j := 0; j < len(rsub); j++ {
			if rs[i+j] != rsub[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
