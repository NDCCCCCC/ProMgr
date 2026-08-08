// Package dsl 是 Phase 4 自研的物料筛选表达式引擎（D-01/D-04）。
//
// 设计目标：
//   - 三阶段 pipeline：lexer → 递归下降 parser → 类型化 WhereClause；
//   - 中文标签 ↔ schema 列名双映射（FieldMeta），错误含行号 + 出错片段 + top-3 建议；
//   - **本子包绝不产出 SQL 字符串**，也不引 database/sql / gorm / net/http。
//     WhereClause.Column 仅来自 FieldMeta 白名单（非用户原文），Value 是 Go 原生类型。
//     翻译为 GORM WHERE 是 service 层的职责（参数化，禁字符串拼接）。
//
// 语法（EBNF，详见 README.md）：
//
//	expr        = or_expr
//	or_expr     = and_expr ( "or" and_expr )*
//	and_expr    = primary  ( "and" primary  )*
//	primary     = "(" or_expr ")" | comparison
//	comparison  = field op value
package dsl

// Field 描述一个可被 DSL 索引的物料字段元数据（D-02）。
type Field struct {
	Code    string            // schema 列名（白名单值，service 层据此拼参数化查询）
	Display string            // 中文显示名
	Type    string            // "string" | "enum" | "number" | "bool"
	Enum    []string          // enum 字段的合法 code 集合
	Ops     []string          // 该字段允许的操作符子集
	Alias   map[string]string // 中文别名 → 枚举 code（lifecycle 等枚举字段用）
}

// fieldDef 是 FieldMeta 的构造助手，避免每个 entry 重复写 Display/Code。
type fieldDef struct {
	code    string
	display string
	typ     string
	enum    []string
	ops     []string
	alias   map[string]string
}

// fieldDefs 是全部可筛字段的定义。双 key（中文 Display + 英文 Code）在 init 时展开。
//
// 覆盖 model.Material 的可筛列。`package` / `resistance` / `capacitance` /
// `tolerance` / `power_rating` / `voltage_rating` 这些电气参数列在 model.Material
// 当前 schema 里没有独立列（D-01 锁 schema 不改表），按演示叙事仍纳入 FieldMeta ——
// 若某 code 在 DB 无对应列，service 层查询会触发 SQL 错误并被 smoke 测试捕获。
// MVP 演示主线只依赖 code/name/category/manufacturer/lifecycle/is_avl/rohs_compliant
// 这些确实存在的列；电气参数字段为 v2 预留（README 注明）。
var fieldDefs = []fieldDef{
	{code: "code", display: "编码", typ: "string", ops: []string{"=", "!=", "contains"}},
	{code: "name", display: "名称", typ: "string", ops: []string{"=", "!=", "contains"}},
	{code: "category", display: "类别", typ: "string", ops: []string{"=", "!=", "contains"}},
	{code: "manufacturer", display: "制造商", typ: "string", ops: []string{"=", "!=", "contains"}},
	{
		code: "package", display: "封装", typ: "enum",
		enum: []string{"0402", "0603", "0805", "1206", "SOT-23", "QFN-32"},
		ops:  []string{"=", "!=", "in", "not in"},
	},
	{code: "resistance", display: "阻值", typ: "number", ops: []string{"=", "!=", "<", "<=", ">", ">="}},
	{code: "capacitance", display: "容值", typ: "number", ops: []string{"=", "!=", "<", "<=", ">", ">="}},
	{code: "tolerance", display: "容差", typ: "string", ops: []string{"=", "!="}},
	{code: "power_rating", display: "功率", typ: "number", ops: []string{"=", "!=", "<", "<=", ">", ">="}},
	{code: "voltage_rating", display: "电压", typ: "number", ops: []string{"=", "!=", "<", "<=", ">", ">="}},
	{
		code: "lifecycle", display: "生命周期", typ: "enum",
		enum: []string{"mass_production", "nrnd", "ltb", "eol"},
		ops:  []string{"=", "!=", "in", "not in"},
		alias: map[string]string{
			"量产": "mass_production",
			"NRND": "nrnd",
			"LTB":  "ltb",
			"EOL":  "eol",
		},
	},
	{code: "is_avl", display: "AVL", typ: "bool", ops: []string{"=", "!="}},
	{code: "rohs_compliant", display: "RoHS", typ: "bool", ops: []string{"=", "!="}},
}

// FieldMeta 是字段元数据表，双 key：中文 Display 与英文 Code 均可查（D-02）。
var FieldMeta map[string]Field

func init() {
	FieldMeta = make(map[string]Field, len(fieldDefs)*2)
	for _, d := range fieldDefs {
		f := Field{Code: d.code, Display: d.display, Type: d.typ, Enum: d.enum, Ops: d.ops, Alias: d.alias}
		// 双 key：中文 + 英文都映射到同一 Field（同一指针值则没必要，值拷贝即可）
		FieldMeta[d.display] = f
		FieldMeta[d.code] = f
	}
}

// lookupField 按中文 Display 或英文 Code 查字段。未命中返回 false。
func lookupField(name string) (Field, bool) {
	f, ok := FieldMeta[name]
	return f, ok
}

// suggestFields 用 Levenshtein 距离对全部 Display + Code 排序，返回最近的 n 个名字（D-02）。
//
// 用于错误信息「最近合法字段：A / B / C」—— 用户输错字时给出可操作的纠正建议。
func suggestFields(wrong string, n int) []string {
	type cand struct {
		name string
		dist int
	}
	var cands []cand
	for key, f := range FieldMeta {
		// 双 key 会有重复，按 Display 去重：只把 Display 作为建议候选。
		if key != f.Display {
			continue
		}
		cands = append(cands, cand{name: f.Display, dist: levenshtein(wrong, f.Display)})
	}
	// 短输入时也比对英文 code（用户可能输半截英文）
	for _, f := range uniqueCodes() {
		cands = append(cands, cand{name: f.Code, dist: levenshtein(wrong, f.Code)})
	}
	// 按距离升序，距离相同按名字稳定
	for i := 0; i < len(cands); i++ {
		for j := i + 1; j < len(cands); j++ {
			if cands[j].dist < cands[i].dist {
				cands[i], cands[j] = cands[j], cands[i]
			}
		}
	}
	if n > len(cands) {
		n = len(cands)
	}
	out := make([]string, 0, n)
	seen := map[string]bool{}
	for _, c := range cands {
		if seen[c.name] {
			continue
		}
		seen[c.name] = true
		out = append(out, c.name)
		if len(out) >= n {
			break
		}
	}
	return out
}

// uniqueCodes 返回去重后的全部 Field（按 Display 唯一），供 suggestFields 比对 code。
func uniqueCodes() []Field {
	seen := map[string]bool{}
	out := make([]Field, 0, len(fieldDefs))
	for _, d := range fieldDefs {
		if seen[d.display] {
			continue
		}
		seen[d.display] = true
		out = append(out, FieldMeta[d.display])
	}
	return out
}

// levenshtein 计算两字符串的编辑距离（插入/删除/替换各 1）。
//
// 用于错误信息「最近合法字段」的模糊匹配。输入通常很短（≤8 rune），
// O(m*n) DP 在演示规模下完全够用。
func levenshtein(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			curr[j] = m
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

// opAllowed 判断 op 是否在 field.Ops 子集内。
func opAllowed(f Field, op string) bool {
	for _, o := range f.Ops {
		if o == op {
			return true
		}
	}
	return false
}
