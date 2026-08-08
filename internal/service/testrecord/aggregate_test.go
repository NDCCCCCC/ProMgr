package testrecord_test

// 03-02 aggregate.go 单测 — D-08 整单 Result 聚合：
//   - 任一 NG → NG
//   - 全 OK  → OK
//   - 其他  → TBD（含 NA / TBD / 空）
//
// 关键：必须忽略 client.Result 字段，全部用 service 自己算出来的 authoritative items。

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/CPIC/promgr/internal/model"
	testrecordsvc "github.com/CPIC/promgr/internal/service/testrecord"
)

// TestAggregateResult_AnyNGWins：任一 item NG → Record.Result=NG。
func TestAggregateResult_AnyNGWins(t *testing.T) {
	items := []model.TestRecordItem{
		{Judgement: model.JudgementOK},
		{Judgement: model.JudgementNG},
		{Judgement: model.JudgementOK},
	}
	assert.Equal(t, model.JudgementNG, testrecordsvc.AggregateResult(items))
}

// TestAggregateResult_AllOK：全 OK → OK。
func TestAggregateResult_AllOK(t *testing.T) {
	items := []model.TestRecordItem{
		{Judgement: model.JudgementOK},
		{Judgement: model.JudgementOK},
	}
	assert.Equal(t, model.JudgementOK, testrecordsvc.AggregateResult(items))
}

// TestAggregateResult_MixedNAAndTBD：含 NA 或 TBD 但无 NG → TBD。
func TestAggregateResult_MixedNAAndTBD(t *testing.T) {
	items := []model.TestRecordItem{
		{Judgement: model.JudgementOK},
		{Judgement: model.JudgementNA},
		{Judgement: model.JudgementTBD},
	}
	assert.Equal(t, model.JudgementTBD, testrecordsvc.AggregateResult(items))
}

// TestAggregateResult_EmptyItems：空 items → TBD（保守默认，待用户补录）。
func TestAggregateResult_EmptyItems(t *testing.T) {
	assert.Equal(t, model.JudgementTBD, testrecordsvc.AggregateResult(nil))
}

// TestAggregateResult_IgnoresClientResult：items 全 OK 即便客户端 record.Result=NG，service 仍返 OK
//（D-08 权威聚合 + D-09 service 层复算防 client 篡改）。
func TestAggregateResult_IgnoresClientResult(t *testing.T) {
	items := []model.TestRecordItem{
		{Judgement: model.JudgementOK},
		{Judgement: model.JudgementOK},
	}
	// AggregateResult 仅消费 items 切片，不接收 record.Result —— 此断言通过类型系统保证。
	assert.Equal(t, model.JudgementOK, testrecordsvc.AggregateResult(items))
}