// Package board 提供试制批次看板（Board）的业务用例：列 CRUD + 工单 CRUD +
// 拖拽移动 + 阻塞维度。严格遵循架构不变量 #4：service 不引 gin/net/http，
// 全部错误用 sentinel（service.ErrForbidden / ErrNotFound / ErrValidation +
// 本包的 ErrBlocked / ErrInvalidBlockReason）。
//
// Phase 2 锁定：
//   - D-04：Block 原因 Go 端硬编码枚举（本文件）
//   - D-09：删列事务化迁移（column.DeleteWithMigrate）
//   - D-13：MoveTask 幂等（task.MoveTask 同位返 200 不写库）
//   - D-16：is_blocked=true 拖拽 → ErrBlocked（task.MoveTask）
//   - D-18：tester 数据级 ownership（task.MoveTask 调 actor.CanMutate）
package board

// BlockReason 是工单阻塞原因枚举（D-04~D-06 硬编码）。
//
// 与 model.TaskPriority 同模式：DB 字段 varchar(64) 存自由字符串，
// service 层用 const 判权 + IsValidBlockReason 白名单校验。
// Phase 5 NCR 模块如需类似枚举另起 dict 表，与本枚举互不影响。
type BlockReason string

const (
	BlockReasonEquipmentBorrowed BlockReason = "equipment_borrowed" // 设备借出
	BlockReasonCalibration       BlockReason = "calibration"        // 校准
	BlockReasonAwaitingSample    BlockReason = "awaiting_sample"    // 等待样品
	BlockReasonMaterial          BlockReason = "material"           // 物料
	BlockReasonSupplier          BlockReason = "supplier"           // 供应商
	BlockReasonCustomer          BlockReason = "customer"           // 客户
	BlockReasonOther             BlockReason = "other"              // 其他（强制 block_note 非空）
)

// AllBlockReasons 是前端下拉选项与白名单校验的真相源（顺序固定）。
//
// 顺序：6 项业务 const 在前，「其他」最后——便于前端 dropdown 渲染时把
// 「其他」放尾部并附加 textarea。变更此顺序会影响前端展示，慎改。
var AllBlockReasons = []BlockReason{
	BlockReasonEquipmentBorrowed,
	BlockReasonCalibration,
	BlockReasonAwaitingSample,
	BlockReasonMaterial,
	BlockReasonSupplier,
	BlockReasonCustomer,
	BlockReasonOther,
}

// IsValidBlockReason 校验是否是已知 reason（含 "other"）。
//
// service.BlockTask 调用此函数做白名单校验，防止前端 / curl 绕过 dropdown
// 注入任意字符串。返回值用于决定是否返 ErrInvalidBlockReason。
func IsValidBlockReason(r string) bool {
	for _, v := range AllBlockReasons {
		if string(v) == r {
			return true
		}
	}
	return false
}

// BlockReasonLabels 是中文映射，供前端直接 import 共享标签
// （v1 不做 i18n，前端 dropdown 直接读这个 map）。
var BlockReasonLabels = map[BlockReason]string{
	BlockReasonEquipmentBorrowed: "设备借出",
	BlockReasonCalibration:       "校准",
	BlockReasonAwaitingSample:    "等待样品",
	BlockReasonMaterial:          "物料",
	BlockReasonSupplier:          "供应商",
	BlockReasonCustomer:          "客户",
	BlockReasonOther:             "其他",
}
