package testrecord

// 03-02 judge.go — D-05/D-06/D-07 单条 item 判定。
//
// Stub：返回错误 errNotImplemented（**非** sentinel），强制 RED 阶段断言失败。
// GREEN 阶段在 Task 2 用真实实现替换。

import (
	"errors"

	"github.com/CPIC/promgr/internal/model"
)

// errNotImplemented 是 RED 阶段 stub 专用错误（**非 sentinel**），
// 防止「未来实现刚好返 ErrValidation」时测试假 GREEN。
var errNotImplemented = errors.New("testrecord: not implemented yet")

// JudgeItem 对单条 item 按 param.USL/LSL 做闭区间判定（数值）或使用人工判定（非数值）。
//
// 行为契约（D-05/D-06/D-07）：
//   - ParamType=number + value_num 非 nil：
//   - LSL/USL 必至少一个；NaN/Infinity 拒收 → errNotImplemented
//   - param.Required=true + 空值 → errNotImplemented
//   - LSL ≤ x ≤ USL → JudgementOK；否则 JudgementNG
//   - ParamType=number + required=false + 空值 → JudgementTBD
//   - text/enum/bool：使用 manualJudgement；空 + 无 manual → JudgementNA
func JudgeItem(valueNum *float64, valueText string, param *model.TestParam, manualJudgement *model.Judgement) (model.Judgement, error) {
	return "", errNotImplemented
}