// Package analytics 问题库 LIKE 全文检索子域。
//
// 业务语义（D-06 / ANLY-05）：kw 在 problem_library.defect_code / root_causes_json /
// pca_summary 三列上 OR LIKE %kw% 匹配；可选 product/batch/since filter 限定范围；
// 默认按 created_at DESC 最多返 50 条。
//
// 安全（T-07-02/05 mitigate）：
//   - 全参数化 LIKE ?（pattern 仅作占位符的值传入，GORM 驱动转义）；
//   - `grep -c 'fmt.Sprintf.*LIKE' library.go` 必须为 0（验证无字符串拼 SQL）；
//   - 内联 PermLibraryRead check；
//   - Limit(50) 硬上限（T-07-06 DOS mitigate）。
//
// 注：filter 走 applyNcrScope（JOIN ncrs ON problem_library.ncr_id = ncrs.id 已生效）。
package analytics

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// libraryRawRow 是 GORM Scan 目标，列别名与 Select 字段对齐。
//
// CreatedAt 用 time.Time 接收，转 LibraryEntry 时再 Format 为 RFC3339 字符串。
type libraryRawRow struct {
	ID             uint
	NcrID          uint
	NcrCode        string
	DefectCode     string
	Severity       string
	RootCausesJSON string
	PCASummary     string
	CreatedAt      time.Time
}

// SearchLibrary 在 problem_library 三列上 LIKE 全文检索。
//
// 权限：library:read（T-07-02 mitigate）。
// 范围：filter 通过 applyNcrScope 作用（JOIN ncrs 已生效）。
// 关键字：kw 为空（trim 后）时不加 LIKE，返回最近 50 条；非空时三列 OR LIKE %kw%。
// 排序：created_at DESC（最近优先）。
// 上限：50 条（T-07-06）。
// 空集：返 []LibraryEntry{}（非 nil）。
func (s *Service) SearchLibrary(ctx context.Context, a actor.Actor, filter AnalyticsFilter, kw string) ([]LibraryEntry, error) {
	if !a.HasPerm(PermLibraryRead) {
		return nil, service.ErrForbidden
	}

	q := s.DB.WithContext(ctx).Table("problem_library").
		Joins("JOIN ncrs ON ncrs.id = problem_library.ncr_id").
		Select("problem_library.id, problem_library.ncr_id, ncrs.code AS ncr_code, " +
			"problem_library.defect_code, problem_library.severity, " +
			"problem_library.root_causes_json, problem_library.pca_summary, problem_library.created_at")

	// 全参数化 LIKE（T-07-05 mitigate）：pattern 仅作 ? 占位符的 value，绝不拼 SQL 片段
	//
	// Phase 7 07-REVIEW WR-03 fix：escape LIKE 元字符（% _ \）—— 参数化已杜绝 SQL 注入，
	// 但用户输入里的字面 %/_ 仍会被 LIKE 当作通配符（搜「100%」命中全表、搜「v1.2_b」命中
	// 「v1X2Xb」）。escape 后用 ESCAPE '\\' 显式声明转义符，SQLite/MySQL 均兼容。
	// problem_library.defect_code 形如「ELECTRICAL-VOLT」「R-MP-100R-0603」常含下划线/连字符，
	// 不 escape 会让 part-number 检索结果过宽。
	kw = strings.TrimSpace(kw)
	if kw != "" {
		pattern := "%" + escapeLike(kw) + "%"
		q = q.Where(
			"problem_library.defect_code LIKE ? ESCAPE '\\' OR problem_library.root_causes_json LIKE ? ESCAPE '\\' OR problem_library.pca_summary LIKE ? ESCAPE '\\'",
			pattern, pattern, pattern,
		)
	}

	// filter（applyNcrScope 依赖 ncrs 已 JOIN，本方法开头已 JOIN）
	q = filter.applyNcrScope(q)

	q = q.Order("problem_library.created_at DESC").Limit(50)

	var rows []libraryRawRow
	if err := q.Scan(&rows).Error; err != nil {
		// Phase 7 07-REVIEW WR-01 fix：DB 错误映射到 ErrLibrarySearchFailed 哨兵，
		// 让 handler 走 envelope code=10076 而非 default 500。errors.Is 经
		// BusinessError.Is 按 Code 匹配，所以构造同 Code 的 BusinessError 即可。
		// 保留原始 err 上下文（"search library: ..."）进 Msg 以便排障。
		return nil, service.BusinessError{
			Code: service.CodeLibrarySearchFailed,
			Msg:  fmt.Sprintf("search library: %v", err),
		}
	}

	out := make([]LibraryEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, LibraryEntry{
			ID:             r.ID,
			NcrID:          r.NcrID,
			NcrCode:        r.NcrCode,
			DefectCode:     r.DefectCode,
			Severity:       r.Severity,
			RootCausesJSON: r.RootCausesJSON,
			PCASummary:     r.PCASummary,
			CreatedAt:      r.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

// escapeLike 转义 SQL LIKE 元字符（\ % _），让用户输入里的字面 %/_ 不被当作通配符。
//
// 配合 LIKE ? ESCAPE '\\' 使用：SQLite 在声明 ESCAPE 后会把 \ 视为转义符；MySQL 默认同样
// 行为。注意：必须先转义 \ 自身，否则输入「a\b」会变成「a\b」→「a\\b」（正确）而非漏转。
//
// 不防 SQL 注入（参数化已防），只防「搜 100% 命中全表」这类语义异常。
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
