// Package batch 的代码生成器（code.go）。
//
// D-23 决策：Batch.code 与 Ncr.code 共用同一套 generator 函数。
//
//	Batch.code: <product_code>-<stage>-<seq:02d>    例 PRJ001-EVT-01
//	Ncr.code:   NCR-<YYYYMMDD>-<seq:03d>            例 NCR-20260808-001
//
// seq 自增规则：查表「以 pattern 前缀 + 当日日期」匹配的最大序号 + 1；无记录时从 1 开始。
package batch

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
)

// GenerateBatchCode 为指定 product + stage 计算下一可用 Batch.code。
//
// 实现要点（实测先于文档）：
//   - 取 code LIKE '<product>-<stage>-%' 的所有行，用 GORM 表达式 SUBSTR 取末两位的数字。
//   - GORM 没有直接的 CAST AS INTEGER，用 strconv 兜底。
//   - 若同 product+stage 已有 N 条，返回 N+1；序号补零 2 位。
func GenerateBatchCode(db *gorm.DB, productCode string, stage model.Stage) (string, error) {
	prefix := fmt.Sprintf("%s-%s-", productCode, stage)
	var codes []string
	if err := db.Model(&model.Batch{}).
		Where("code LIKE ?", prefix+"%").
		Pluck("code", &codes).Error; err != nil {
		return "", fmt.Errorf("query batch codes: %w", err)
	}
	next := nextSeqFromCodes(codes, prefix, -2)
	return fmt.Sprintf("%s%02d", prefix, next), nil
}

// GenerateNcrCode 为指定日期生成下一可用 Ncr.code。
//
// 格式：NCR-<YYYYMMDD>-<seq:03d>。seq 是当日已开 NCR 单数 + 1。
func GenerateNcrCode(db *gorm.DB, day time.Time) (string, error) {
	dateStr := day.UTC().Format("20060102")
	prefix := fmt.Sprintf("NCR-%s-", dateStr)
	var codes []string
	if err := db.Model(&model.Ncr{}).
		Where("code LIKE ?", prefix+"%").
		Pluck("code", &codes).Error; err != nil {
		return "", fmt.Errorf("query ncr codes: %w", err)
	}
	next := nextSeqFromCodes(codes, prefix, -3)
	return fmt.Sprintf("%s%03d", prefix, next), nil
}

// nextSeqFromCodes 解析 codes 中以 prefix 开头、末 tailLen 位为数字序列的项，
// 返回 max+1；空集合返回 1。
//
// 实现按 SPEC：取所有以 prefix 开头、去掉 prefix 后剩下尾 tailLen 位能解析为整数的值。
// 不依赖 SQL CAST AS INTEGER（GORM modernc SQLite 不支持），用纯 Go 解析更可靠。
func nextSeqFromCodes(codes []string, prefix string, tailLen int) int {
	max := 0
	for _, c := range codes {
		if len(c) < len(prefix) || c[:len(prefix)] != prefix {
			continue
		}
		// 跳过日期/分隔符后的最后 tailLen 位
		tail := c[len(prefix)+len(c)-len(prefix)+tailLen:]
		var n int
		_, err := fmt.Sscanf(tail, "%d", &n)
		if err != nil {
			continue
		}
		if n > max {
			max = n
		}
	}
	return max + 1
}