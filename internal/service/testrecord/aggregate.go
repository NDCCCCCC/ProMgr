package testrecord

// 03-02 aggregate.go — D-08 整单 Result 聚合。
//
// Stub：返回 JudgementTBD（**非** 期望值），强制 RED 阶段断言失败。
// GREEN 阶段在 Task 2 用真实实现替换。

import "github.com/CPIC/promgr/internal/model"

// AggregateResult 按 D-08 聚合：
//   - 任一 NG → NG
//   - 全 OK  → OK
//   - 其他  → TBD（含 NA / TBD / 空）
//
// 不信任 client 传入的 record.Result；只用 items 切片。
func AggregateResult(items []model.TestRecordItem) model.Judgement {
	return model.JudgementTBD
}