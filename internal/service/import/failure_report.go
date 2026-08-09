// Package materialimport — failure_report.go 失败行 XLSX 报告生成 + 上传（Phase 6 06-03a DATA-03）。
//
// 业务流：
//   - StreamMaterials 收集 []RowError 后调用 BuildFailureReport
//   - 用 excelize.NewFile 生成 XLSX：4 列（行号 / 列 / 原始值 / 失败原因）
//   - 写入 bytes.Buffer → attachment.Service.Upload（state=temp）
//   - 调 attachment.Service.ConfirmBatchTx 把 state 改 confirmed + 绑定 biz_type=import_task
//     + biz_id=jobID（plan acceptance：state=confirmed，import task IS the biz owner）
//
// 安全不变量：
//   - biz_id=jobID 是内存态 uint，无 FK 约束（attachments 扁平多态，service 层保证关系）
//   - confirmed 状态不会被 attachment GC 回收（gc.go WHERE state='temp' 硬编码）
//   - 失败报告写盘失败不阻塞主流程（StreamMaterials 仅 slog.Warn，继续推进到 Status=completed）
package materialimport

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// failureReportSheet 是生成的 XLSX 中数据所在的 sheet 名。
const failureReportSheet = "Failures"

// failureReportBizType 是失败报告 attachment 的 biz_type 值。
//
// 与 attachments 表的 model.BizType 字符串值对齐 —— 取 "import_task"（非既有 model.BizType*
// 常量；Phase 6 06-03a 引入此新 biz 关系，attachments.biz_type 是 free-form string）。
const failureReportBizType model.BizType = "import_task"

// BuildFailureReport 把失败行列表序列化为 XLSX，上传为 attachment，返回 attachment ID。
//
// 失败报告 XLSX 4 列（行号 / 列 / 原始值 / 失败原因），每行对应一条 RowError。
// 上传后立即 ConfirmBatchTx 改 state=confirmed + 绑 biz_type=import_task + biz_id=jobID
// （jobID 是 in-memory uint，attachments 表扁平多态无 FK 约束，biz_id 仅做语义关联）。
//
// 调用方：StreamMaterials 在 len(failures) > 0 时调用；失败时 slog.Warn 但不阻塞主流程
// （用户从 GET /import/materials/:job_id 的 failure_attachment_id=null 看到无报告可下载）。
//
// **06-03a RED stub**：返回 errRedPhase。
func (s *Service) BuildFailureReport(ctx context.Context, a actor.Actor, jobID uint, failures []RowError) (uint, error) {
	_ = ctx
	_ = a
	_ = jobID
	_ = failures
	return 0, errRedPhase
}
