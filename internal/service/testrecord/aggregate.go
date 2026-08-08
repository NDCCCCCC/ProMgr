package testrecord

// 03-02 aggregate.go — D-08 整单 Result 聚合。
//
// 规则（按锁定的优先级）：
//   - 任一 NG → NG（D-08 核心：触发 NCR handoff）
//   - 全 OK  → OK
//   - 其他  → TBD（含 NA / TBD / 空 — 保守默认，待用户补录）
//
// 不信任 client 传入的 record.Result；只用 items 切片复算防 client 篡改（D-09）。

import "github.com/CPIC/promgr/internal/model"

// AggregateResult 按 D-08 聚合（详见上方注释）。
func AggregateResult(items []model.TestRecordItem) model.Judgement {
	if len(items) == 0 {
		return model.JudgementTBD
	}
	allOK := true
	for _, it := range items {
		switch it.Judgement {
		case model.JudgementNG:
			return model.JudgementNG
		case model.JudgementOK:
			// continue
		default:
			// NA / TBD / 空 → 全 OK 不成立
			allOK = false
		}
	}
	if allOK {
		return model.JudgementOK
	}
	return model.JudgementTBD
}