package dsl

import "testing"

// TestEscapeLike 验证 LIKE 通配符转义覆盖三种字符与空串/普通子串。
//
// 关键点：必须先转义 `\`（避免后续插入的 `\` 被自己转义），再转义 `%` `_`。
// 顺序错误会导致 `\%` 变 `\\%`（`\` 被 `\\` 替换后再处理 `%`，但实际我们
// 这里只对单字符 `\` 做替换，所以顺序：先 `\` → `\\`，后 `%` → `\%`、
// `_` → `\_`，这正是 SQLite/MySQL `ESCAPE '\'` 默认约定的转义形式）。
func TestEscapeLike(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"plain substring", "abc", "abc"},
		{"with percent", "a%b", `a\%b`},
		{"with underscore", "a_b", `a\_b`},
		{"with backslash", `a\b`, `a\\b`},
		{"all three", `100%_test\x`, `100\%\_test\\x`},
		{"literal % only", "%", `\%`},
		{"literal _ only", "_", `\_`},
		{"leading percent", "%abc", `\%abc`},
		{"trailing underscore", "abc_", `abc\_`},
		{"chinese substring no wildcard", "电阻10K", "电阻10K"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := EscapeLike(c.in)
			if got != c.want {
				t.Errorf("EscapeLike(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
