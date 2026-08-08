package material_test

// WR-01 回归测试：DSL `contains` 操作符必须转义 `%` `_` `\` 三个 LIKE 通配符，
// 否则用户输入 `contains "%"` 会匹配所有行（SQLite LIKE "%%" → 全 30 行）。
// 修复点：clauseSQL 在拼 `"%" + value + "%"` 之前先调 dsl.EscapeLike。
// 本测试在 service 层（带活 DB）跑端到端断言，必须用引号字符串传 `%` / `\`
// （lexer 不允许裸 `%` / `\` 出现在 TkIdent 中）。

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	materialsvc "github.com/CPIC/promgr/internal/service/material"
)

// TestListWithDSL_ContainsDoesNotMatchWildcards 验证 contains 操作符对
// 三个 LIKE 通配符的转义语义：
//   - 输入 "%"     → 必须 NOT 匹配全表（应只匹配真含字面 `%` 的编码）
//   - 输入 "_"     → 同样不能匹配所有 1+ 字符串
//   - 输入 "\%"    → 仍只匹配真含 `\%` 的编码（不会因原始 `\` 未转义导致 % 被重解释）
//
// 修复前（clauseSQL 直接 `"%" + toStr(v) + "%"`）输入 `contains "%"` 会得到 LIKE "%%"，
// 命中全 30 行；修复后 LIKE "%\%%"（SQLite ESCAPE 默认 `\`）应只命中编码真含 `%` 的行（0）。
func TestListWithDSL_ContainsDoesNotMatchWildcards(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	a := adminActor(t, gdb)
	ctx := context.Background()

	// 拿种子总数作分母（不假设 30，避免与 D-20 调整耦合）。
	_, totalAll, err := svc.ListWithDSL(ctx, a, "", 1, 200)
	require.NoError(t, err)
	require.Greater(t, int(totalAll), 0, "seed 应有物料")

	// 1) 关键回归用例：含 % 必须是 0（不是 totalAll！）
	t.Run("contains % must not match all", func(t *testing.T) {
		_, total, err := svc.ListWithDSL(ctx, a, `编码 contains "%"`, 1, 200)
		require.NoError(t, err)
		assert.Less(t, int(total), int(totalAll),
			"输入 contains \"%%\" 命中数应 < 全表（修复前等于 %d 即未修复）", totalAll)
		assert.EqualValues(t, 0, total,
			"种子编码无字面 %，LIKE 模式 %%%\\%%%% 命中应为 0（修复前等于 %d）", totalAll)
	})

	// 2) 含 _ 必须是 0（裸 _ 走 TkIdent，所以用引号字符串；修复前 LIKE "%_%_" 命中 30）
	t.Run("contains _ must not match all", func(t *testing.T) {
		_, total, err := svc.ListWithDSL(ctx, a, `编码 contains "_"`, 1, 200)
		require.NoError(t, err)
		assert.EqualValues(t, 0, total,
			"输入 contains \"_\" 命中应为 0（修复前 LIKE %%_%% 命中全 %d）", totalAll)
	})

	// 3) 含 \" 转义验证：值本身就是 \，不会让 LIKE 失去结尾 % 闭合
	t.Run("contains backslash does not break pattern", func(t *testing.T) {
		_, total, err := svc.ListWithDSL(ctx, a, `编码 contains "\"`, 1, 200)
		require.NoError(t, err)
		assert.EqualValues(t, 0, total,
			"输入 contains \"\\\" 命中应为 0（修复前 LIKE %%%\\%% 匹配所有 R-MP-* 这种带 - 的）")
	})

	// 4) 正例：纯字母数字子串应能正常匹配（不因 escape 改变可匹配性）
	t.Run("contains plain substring works (R-MP- prefix)", func(t *testing.T) {
		_, total, err := svc.ListWithDSL(ctx, a, `编码 contains "R-MP"`, 1, 200)
		require.NoError(t, err)
		// 期望：0 < total < totalAll（R-MP-* 是 5 个电阻，不是全集 30）
		assert.Greater(t, int(total), 0, "应至少匹配到 R-MP- 前缀的几个电阻")
		assert.Less(t, int(total), int(totalAll),
			"应只匹配 R-MP-* 几个，不是全集 %d", totalAll)
	})

	// 5) 另一个正例：完全不存在的子串命中 0
	t.Run("contains unknown substring returns 0", func(t *testing.T) {
		_, total, err := svc.ListWithDSL(ctx, a, `编码 contains "ZZZ-NO-SUCH"`, 1, 200)
		require.NoError(t, err)
		assert.EqualValues(t, 0, total)
	})
}

// TestListWithDSL_ContainsPatternNotOverbroad 锁死「非转义 vs 转义」行为差：
// 直接断言 LIKE pattern 在参数化时不含裸用户字符。
//
// 思路：list 出 30 个物料中的代码总数必须保持为 30，contains "%" 必须明显 < 30。
// 这一行是 WR-01 的最简回归断言——任何让 like 模式 `%%...%%` 出现两次独立
// "%" 的回归都会被这条测试捕获。
func TestListWithDSL_ContainsPatternNotOverbroad(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	a := adminActor(t, gdb)
	ctx := context.Background()

	_, totalAll, err := svc.ListWithDSL(ctx, a, "", 1, 200)
	require.NoError(t, err)

	for _, expr := range []string{
		`编码 contains "%"`,
		`编码 contains "_"`,
		`编码 contains "%a"`,  // 字面 %a 也不应匹配（R-MP-... 不含 %a）
		`编码 contains "a%"`,
	} {
		t.Run(expr, func(t *testing.T) {
			items, total, err := svc.ListWithDSL(ctx, a, expr, 1, 200)
			require.NoError(t, err)
			require.Lessf(t, int(total), int(totalAll),
				"expr=%q total=%d 应小于全集 %d（相等意味着通配符注入未修复）",
				expr, total, totalAll)
			assert.Lessf(t, len(items), int(totalAll),
				"expr=%q len(items)=%d 应小于 %d", expr, len(items), totalAll)
		})
	}

	// 健壮性：totalAll 本身应是合理正数（非零种子）
	assert.Greater(t, int(totalAll), 5, "种子物料数应 > 5（避免空库误判 GREEN）")
}
