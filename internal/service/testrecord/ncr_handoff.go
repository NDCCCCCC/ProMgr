package testrecord

// 03-02 ncr_handoff.go — D-13/D-14/D-16：NG item 暴露稳定 NCR 跳转查询合同。
//
// 11 字段（snake_case）：
//   from / product_id / batch_id / task_id / record_id / item_id / param_id /
//   defect_code / measured_value / lsl / usl / sample_no
//
// 关键不变量：
//   - from == "test_record"
//   - 不创建任何 NCR 行（D-16：Phase 5 NCR 创建页读 URL query 后再创建）
//   - 仅 NG item 触发（OK/NA/TBD → ErrValidation）

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// BuildNcrHandoffURL 生成 NCR 跳转 URL 的 11 字段 query（from=test_record）。
//
// 行为契约（D-13/D-14/D-16）：
//   - 仅 NG item 触发（OK/NA/TBD → ErrValidation）
//   - 不创建 NCR 行（**只**生成 URL query）
//   - Phase 5 NCR 创建页识别 from=test_record 后展开 banner
func (s *Service) BuildNcrHandoffURL(ctx context.Context, a actor.Actor, itemID uint) (map[string]string, error) {
	if !a.HasPerm(model.PermTestRecordRead) {
		return nil, service.ErrForbidden
	}
	// 1. 加载 item + record + param + batch + product
	var item model.TestRecordItem
	if err := s.DB.WithContext(ctx).First(&item, itemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestRecordNotFound
		}
		return nil, fmt.Errorf("lookup test record item: %w", err)
	}
	if item.Judgement != model.JudgementNG {
		return nil, service.Validation(map[string]string{
			"judgement": "仅 NG item 可触发 NCR 跳转",
		})
	}
	var rec model.TestRecord
	if err := s.DB.WithContext(ctx).First(&rec, item.RecordID).Error; err != nil {
		return nil, fmt.Errorf("lookup test record: %w", err)
	}
	var param model.TestParam
	if err := s.DB.WithContext(ctx).First(&param, item.ParamID).Error; err != nil {
		return nil, fmt.Errorf("lookup test param: %w", err)
	}
	var batch model.Batch
	if err := s.DB.WithContext(ctx).First(&batch, rec.BatchID).Error; err != nil {
		return nil, fmt.Errorf("lookup batch: %w", err)
	}
	// product_id 不必加载 entity —— batch.ProductID 已是数值。

	// 2. 构造 11 字段（snake_case，Phase 5 NCR 页 router.push 消费）
	q := map[string]string{
		"from":           "test_record",
		"product_id":     strconv.FormatUint(uint64(batch.ProductID), 10),
		"batch_id":       strconv.FormatUint(uint64(rec.BatchID), 10),
		"task_id":        strconv.FormatUint(uint64(rec.TaskID), 10),
		"record_id":      strconv.FormatUint(uint64(rec.ID), 10),
		"item_id":        strconv.FormatUint(uint64(item.ID), 10),
		"param_id":       strconv.FormatUint(uint64(param.ID), 10),
		"defect_code":    item.DefectCode,
		"measured_value": formatFloatPtr(item.ValueNum),
		"lsl":            formatFloatPtr(param.LSL),
		"usl":            formatFloatPtr(param.USL),
		"sample_no":      rec.SampleNo,
	}
	return q, nil
}

// formatFloatPtr 把 *float64 转 string（空指针返空字符串 —— 前端 NCR 页处理 missing）。
//
// 关键：与 snapshot 不同 —— 这里用 param 当前的 USL/LSL（Phase 5 NCR 创建页可与历史 snapshot
// 区分；D-13/D-14 锁定 11 字段语义 = 携带 NG 现场上下文）。
func formatFloatPtr(p *float64) string {
	if p == nil {
		return ""
	}
	return strconv.FormatFloat(*p, 'f', -1, 64)
}

// actor 引用避免 unused import 警告。
var _ = actor.Actor{}