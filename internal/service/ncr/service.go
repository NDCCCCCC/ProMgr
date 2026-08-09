// Package ncr 承载 NCR/8D 业务用例层。严格遵循架构不变量 #4：service 不引 gin/net/http。
//
// 错误约定：业务错误以 service.BusinessError（带 Code）形式表达；package 级别名
// 见 errors.go。handler 层 writeNcrError 用 errors.Is 按 Code 命中后映射 HTTP 状态。
package ncr

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// Service 是 NCR/8D 业务用例的聚合根。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// CreateFromRecordInput 是 CreateFromRecord 的入参（手动补字段）。
type CreateFromRecordInput struct {
	Title         string
	Description   string
	OwnerID       *uint
	ReportedByID  *uint
	DueAt         *time.Time
	Severity      *model.NcrSeverity
}

// UpdateInput 是 Update 的入参（指针字段 partial update）。
type UpdateInput struct {
	Title        *string
	Description  *string
	OwnerID      *uint
	ReportedByID *uint
	DueAt        *time.Time
	Severity     *model.NcrSeverity
}

// ListFilter 是 List 的多维筛选 + 分页。
type ListFilter struct {
	Status     string
	Severity   string
	DefectCode string
	OwnerID    *uint
	BatchID    *uint
	Page       int
	PageSize   int
}

// NcrDetail 是 GetDetail 的聚合返回值（含子资源 + 可跳转态 + 当前 actor 的 ownership flags）。
//
// IsTeamMember / IsReporter 是 [Fix 2.3] 前端 canEdit 的唯一数据源；服务端按当前 actor
// 计算注入，禁止前端重算 ownership。
type NcrDetail struct {
	*model.Ncr
	Causes              []model.NcrCause      `json:"causes"`
	TeamMembers         []model.NcrTeamMember `json:"team_members"`
	IcaScopes           []model.NcrIcaScope   `json:"ica_scopes"`
	Steps               []model.NcrStep       `json:"steps"`
	VerificationRecord  *model.TestRecord     `json:"verification_record,omitempty"`
	AvailableTransitions []model.NcrStatus    `json:"available_transitions"`
	CompletedSteps      []model.DStep         `json:"completed_steps"`
	IsTeamMember        bool                  `json:"is_team_member"`
	IsReporter          bool                  `json:"is_reporter"`
}

// HandoffContext 是 Fix 2.2 GET /test-record-items/:id 的 11 字段预填上下文。
type HandoffContext struct {
	ProductID     *uint    `json:"product_id"`
	BatchID       uint     `json:"batch_id"`
	TaskID        uint     `json:"task_id"`
	RecordID      uint     `json:"record_id"`
	ItemID        uint     `json:"item_id"`
	ParamID       uint     `json:"param_id"`
	DefectCode    string   `json:"defect_code"`
	MeasuredValue *float64 `json:"measured_value"`
	LSL           *float64 `json:"lsl"`
	USL           *float64 `json:"usl"`
	SampleNo      string   `json:"sample_no"`
}

// GenerateCode 生成 NCR-YYYYMMDD-NNN（按当日序号原子递增，跨日重置）。
//
// 简化锁：SQLite WAL 单 writer + UNIQUE INDEX idx_ncr_code 兜底；如重号 INSERT 触发冲突，
// 捕 UniqueConstraintError 后重试一次（O(1) 实战足够）。
func (s *Service) GenerateCode(ctx context.Context, day time.Time) (string, error) {
	dayStr := day.Format("20060102")
	prefix := "NCR-" + dayStr + "-"

	var count int64
	if err := s.DB.WithContext(ctx).Model(&model.Ncr{}).
		Where("code LIKE ?", prefix+"%").
		Count(&count).Error; err != nil {
		return "", fmt.Errorf("count ncr codes: %w", err)
	}
	return fmt.Sprintf("%s%03d", prefix, count+1), nil
}

// CreateFromRecord 从 NG 检验项一键创建 NCR，自动携带 5 项。
//
// D-03 自动携带：batch_id / task_id / record_id / defect_code / severity（不可改）。
// D-22 / D-26 service 校验 + actor 上下文。
func (s *Service) CreateFromRecord(ctx context.Context, a actor.Actor, recordID, itemID uint, in CreateFromRecordInput) (*model.Ncr, error) {
	if !a.HasPerm(model.PermNcrWrite) {
		return nil, service.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" {
		return nil, service.Validation(map[string]string{"title": "required"})
	}

	tx := s.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	var item model.TestRecordItem
	if err := tx.First(&item, itemID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup test record item: %w", err)
	}
	if item.RecordID != recordID {
		tx.Rollback()
		return nil, service.Validation(map[string]string{"record_id": "与 item 不匹配"})
	}

	var record model.TestRecord
	if err := tx.First(&record, recordID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup test record: %w", err)
	}

	var batch model.Batch
	if err := tx.First(&batch, record.BatchID).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("lookup batch: %w", err)
	}
	var task model.TestTask
	if err := tx.First(&task, record.TaskID).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("lookup task: %w", err)
	}

	severity := model.NcrSeverityMajor
	if in.Severity != nil && *in.Severity != "" {
		severity = *in.Severity
	} else if item.Judgement == model.JudgementNG {
		severity = model.NcrSeverityMajor
	} else {
		severity = model.NcrSeverityMinor
	}

	ownerID := a.UserID
	if in.OwnerID != nil && *in.OwnerID != 0 {
		ownerID = *in.OwnerID
	}
	reporterID := a.UserID
	if in.ReportedByID != nil && *in.ReportedByID != 0 {
		reporterID = *in.ReportedByID
	}

	batchID := batch.ID
	taskID := task.ID
	recID := record.ID
	ncr := model.Ncr{
		Title:        in.Title,
		Description:  in.Description,
		Status:       model.NcrStatusOpen,
		Severity:     severity,
		Disposition:  model.NcrDispositionUndecided,
		BatchID:      &batchID,
		TaskID:       &taskID,
		RecordID:     &recID,
		DefectCode:   item.DefectCode,
		OwnerID:      &ownerID,
		ReportedByID: &reporterID,
		DueAt:        in.DueAt,
	}

	// GenerateCode is Count+1; a concurrent insert can still trip the UNIQUE
	// index idx_ncr_code. GenerateCode's doc promised one retry (Phase 5
	// code-review CR-07) — implement it: regenerate + retry once on a UNIQUE
	// conflict. One retry is O(1) and sufficient on SQLite WAL (single writer);
	// it also future-proofs the MySQL/cron path.
	var createErr error
	for attempt := 0; attempt < 2; attempt++ {
		code, gErr := s.GenerateCode(ctx, time.Now())
		if gErr != nil {
			tx.Rollback()
			return nil, gErr
		}
		ncr.Code = code
		createErr = tx.Create(&ncr).Error
		if createErr == nil {
			break
		}
		if errors.Is(createErr, gorm.ErrDuplicatedKey) || strings.Contains(createErr.Error(), "UNIQUE") {
			continue
		}
		tx.Rollback()
		return nil, fmt.Errorf("create ncr: %w", createErr)
	}
	if createErr != nil {
		tx.Rollback()
		return nil, fmt.Errorf("create ncr (code conflict, retry exhausted): %w", createErr)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit ncr: %w", err)
	}
	return &ncr, nil
}

// GetDetail 聚合返回 NcrDetail（子资源 + 可跳转态 + actor ownership flags）。
func (s *Service) GetDetail(ctx context.Context, a actor.Actor, ncrID uint) (*NcrDetail, error) {
	if !a.HasPerm(model.PermNcrRead) {
		return nil, service.ErrForbidden
	}

	var ncr model.Ncr
	if err := s.DB.WithContext(ctx).First(&ncr, ncrID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup ncr: %w", err)
	}

	var causes []model.NcrCause
	if err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).Order("level, sort_order, id").Find(&causes).Error; err != nil {
		return nil, fmt.Errorf("load causes: %w", err)
	}
	var team []model.NcrTeamMember
	if err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).Order("id").Preload("User").Find(&team).Error; err != nil {
		return nil, fmt.Errorf("load team: %w", err)
	}
	var scopes []model.NcrIcaScope
	if err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).Order("id").Find(&scopes).Error; err != nil {
		return nil, fmt.Errorf("load ica scopes: %w", err)
	}
	var steps []model.NcrStep
	if err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).Order("step, id").Find(&steps).Error; err != nil {
		return nil, fmt.Errorf("load steps: %w", err)
	}

	var verification *model.TestRecord
	if ncr.VerificationRecordID != nil {
		var v model.TestRecord
		if err := s.DB.WithContext(ctx).First(&v, *ncr.VerificationRecordID).Error; err == nil {
			verification = &v
		}
	}

	available := AllowedTransitions(ncr.Status)
	completed := make([]model.DStep, 0, len(steps))
	for _, st := range steps {
		if st.CompletedAt != nil {
			completed = append(completed, st.Step)
		}
	}

	isTeam, err := IsTeamMember(ctx, s.DB, a, ncrID)
	if err != nil {
		return nil, err
	}
	isReporter := false
	if ncr.ReportedByID != nil && *ncr.ReportedByID == a.UserID {
		isReporter = true
	}
	if ncr.OwnerID != nil && *ncr.OwnerID == a.UserID {
		isReporter = true
	}

	return &NcrDetail{
		Ncr:                 &ncr,
		Causes:              causes,
		TeamMembers:         team,
		IcaScopes:           scopes,
		Steps:               steps,
		VerificationRecord:  verification,
		AvailableTransitions: available,
		CompletedSteps:      completed,
		IsTeamMember:        isTeam,
		IsReporter:          isReporter,
	}, nil
}

// List 多维筛选 + 分页（D-26 ownership 不在 List 体现——NCR 是公共可读的；tester 仅能筛自己名下或 team 内 NCR 见 service 自查）。
func (s *Service) List(ctx context.Context, a actor.Actor, filter ListFilter) ([]model.Ncr, int64, error) {
	if !a.HasPerm(model.PermNcrRead) {
		return nil, 0, service.ErrForbidden
	}
	page, pageSize := normalizeNcrPaging(filter.Page, filter.PageSize)
	q := s.DB.WithContext(ctx).Model(&model.Ncr{})
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Severity != "" {
		q = q.Where("severity = ?", filter.Severity)
	}
	if filter.DefectCode != "" {
		q = q.Where("defect_code = ?", filter.DefectCode)
	}
	if filter.OwnerID != nil {
		q = q.Where("owner_id = ?", *filter.OwnerID)
	}
	if filter.BatchID != nil {
		q = q.Where("batch_id = ?", *filter.BatchID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count ncr: %w", err)
	}
	var items []model.Ncr
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list ncr: %w", err)
	}
	return items, total, nil
}

// Update 修改 NCR 基础字段。tester 走 ownership（admin / team member / reporter）。
func (s *Service) Update(ctx context.Context, a actor.Actor, ncrID uint, in UpdateInput) (*model.Ncr, error) {
	if !a.HasPerm(model.PermNcrWrite) {
		return nil, service.ErrForbidden
	}
	var ncr model.Ncr
	if err := s.DB.WithContext(ctx).First(&ncr, ncrID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup ncr: %w", err)
	}
	if !a.IsAdmin() {
		isTeam, err := IsTeamMember(ctx, s.DB, a, ncrID)
		if err != nil {
			return nil, err
		}
		reporter := (ncr.ReportedByID != nil && *ncr.ReportedByID == a.UserID) ||
			(ncr.OwnerID != nil && *ncr.OwnerID == a.UserID)
		if !isTeam && !reporter {
			return nil, service.ErrForbidden
		}
	}
	if in.Title != nil {
		ncr.Title = *in.Title
	}
	if in.Description != nil {
		ncr.Description = *in.Description
	}
	if in.OwnerID != nil {
		id := *in.OwnerID
		ncr.OwnerID = &id
	}
	if in.ReportedByID != nil {
		id := *in.ReportedByID
		ncr.ReportedByID = &id
	}
	if in.DueAt != nil {
		t := *in.DueAt
		ncr.DueAt = &t
	}
	if in.Severity != nil {
		ncr.Severity = *in.Severity
	}
	if err := s.DB.WithContext(ctx).Save(&ncr).Error; err != nil {
		return nil, fmt.Errorf("save ncr: %w", err)
	}
	return &ncr, nil
}

// Close D8 结案：写 closed_at + status=closed + 调 SinkToLibrary；sink 失败整体回滚。
func (s *Service) Close(ctx context.Context, a actor.Actor, ncrID uint, conclusion string) (*model.Ncr, error) {
	if !a.HasPerm(model.PermNcrClose) {
		return nil, service.ErrForbidden
	}
	if strings.TrimSpace(conclusion) == "" {
		return nil, service.Validation(map[string]string{"conclusion": "required"})
	}

	tx := s.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	var ncr model.Ncr
	if err := tx.First(&ncr, ncrID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup ncr: %w", err)
	}

	now := time.Now()
	ncr.Status = model.NcrStatusClosed
	ncr.ClosedAt = &now
	if err := tx.Save(&ncr).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("save ncr closed: %w", err)
	}

	// D8 step 写 conclusion
	var d8 model.NcrStep
	err := tx.Where("ncr_id = ? AND step = ?", ncrID, model.DStepD8).First(&d8).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		d8 = model.NcrStep{NcrID: ncrID, Step: model.DStepD8, Conclusion: conclusion, CompletedAt: &now}
		if err := tx.Create(&d8).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("create d8 step: %w", err)
		}
	} else if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("lookup d8 step: %w", err)
	} else {
		d8.Conclusion = conclusion
		d8.CompletedAt = &now
		if err := tx.Save(&d8).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("save d8 step: %w", err)
		}
	}

	// Sink to library INSIDE the close tx (Phase 5 code-review WR-03): if the
	// sink fails (e.g. missing root cause / ICA scope) the whole close rolls
	// back, so the system can never end up "closed but unsunk". sinkToLibraryInTx
	// is idempotent (re-close re-returns the existing row).
	if _, err := s.sinkToLibraryInTx(ctx, tx, ncrID); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit close: %w", err)
	}

	return &ncr, nil
}

// UpdateVerificationRecord 设置 D6 关联的新检验记录（D-20 + Pitfall #9）。
//
// 强校验：record 存在 + record.batch_id == ncr.batch_id（同批次约束）；不写裸 UPDATE。
func (s *Service) UpdateVerificationRecord(ctx context.Context, a actor.Actor, ncrID, recordID uint) (*model.Ncr, error) {
	if !a.HasPerm(model.PermNcrWrite) {
		return nil, service.ErrForbidden
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return nil, err
	}
	var ncr model.Ncr
	if err := s.DB.WithContext(ctx).First(&ncr, ncrID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup ncr: %w", err)
	}
	var record model.TestRecord
	if err := s.DB.WithContext(ctx).First(&record, recordID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.Validation(map[string]string{"record_id": "效果验证记录不存在"})
		}
		return nil, fmt.Errorf("lookup test record: %w", err)
	}
	if ncr.BatchID == nil || record.BatchID != *ncr.BatchID {
		return nil, service.Validation(map[string]string{"record_id": "效果验证记录必须属于同一批次"})
	}
	rid := record.ID
	ncr.VerificationRecordID = &rid
	if err := s.DB.WithContext(ctx).Save(&ncr).Error; err != nil {
		return nil, fmt.Errorf("save ncr verification: %w", err)
	}
	return &ncr, nil
}

// IsTeamMember 查 actor 是否在 ncr_team_members 表（D-17）。
func IsTeamMember(ctx context.Context, db *gorm.DB, a actor.Actor, ncrID uint) (bool, error) {
	var c int64
	err := db.WithContext(ctx).Model(&model.NcrTeamMember{}).
		Where("ncr_id = ? AND user_id = ?", ncrID, a.UserID).
		Count(&c).Error
	if err != nil {
		return false, fmt.Errorf("lookup team membership: %w", err)
	}
	return c > 0, nil
}

// assertCanMutate enforces D-26 ownership for NCR sub-resource writes. Admin
// bypasses; otherwise the actor must be a D1 team member OR the reporter/owner
// of the NCR (ReportedByID | OwnerID == actor.UserID).
//
// Phase 5 code-review WR-01: AddCause / DeleteCause / UpdateCause / ToggleRoot /
// AddScope / DeleteScope / AddTeamMember / DeleteTeamMember /
// UpdateVerificationRecord previously checked only the route perm, so any tester
// could mutate any NCR (cross-NCR write hole). Update already had this guard
// inline; it is centralized here.
func (s *Service) assertCanMutate(ctx context.Context, a actor.Actor, ncrID uint) error {
	if a.IsAdmin() {
		return nil
	}
	var ncr model.Ncr
	if err := s.DB.WithContext(ctx).Select("id", "owner_id", "reported_by_id").First(&ncr, ncrID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNcrNotFound
		}
		return fmt.Errorf("lookup ncr ownership: %w", err)
	}
	isTeam, err := IsTeamMember(ctx, s.DB, a, ncrID)
	if err != nil {
		return err
	}
	if isTeam {
		return nil
	}
	if (ncr.ReportedByID != nil && *ncr.ReportedByID == a.UserID) ||
		(ncr.OwnerID != nil && *ncr.OwnerID == a.UserID) {
		return nil
	}
	return service.ErrForbidden
}

// allowedDSteps is the whitelist of real 8D step keys. Audit keys produced by
// NcrStepKeyAudit are written only by transition/approve/reset-sign and must
// never be accepted from PUT /ncrs/:id/steps/:step (CR-02: arbitrary step key).
var allowedDSteps = map[model.DStep]bool{
	model.DStepD1: true, model.DStepD2: true, model.DStepD3: true, model.DStepD4: true,
	model.DStepD5: true, model.DStepD6: true, model.DStepD7: true, model.DStepD8: true,
}

// SaveStep upserts a D-step's content/conclusion inside a single tx and sets
// CompletedAt ONLY after the step's RequiredFields validation passes; a
// validation failure rolls the whole tx back so a half-finished step is never
// persisted as "complete" (Phase 5 code-review CR-02 lockstep guard).
//
// Replaces the old handler-side FirstOrCreate-then-validate path which persisted
// CompletedAt before validation and accepted arbitrary step keys (e.g. "D9").
// step MUST be in {D1..D8}; D-26 ownership enforced via assertCanMutate (WR-01).
// dueAt persists the step's planned completion date (D-11 D5; CR-05) — nil clears
// it; only D5 currently sends it.
func (s *Service) SaveStep(ctx context.Context, a actor.Actor, ncrID uint, step, content, conclusion string, dueAt *time.Time) (*model.NcrStep, error) {
	if !a.HasPerm(model.PermNcrWrite) {
		return nil, service.ErrForbidden
	}
	stepKey := model.DStep(step)
	if !allowedDSteps[stepKey] {
		return nil, service.Validation(map[string]string{"step": "必须为 D1..D8 之一"})
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return nil, err
	}

	tx := s.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	var existing model.NcrStep
	err := tx.Where("ncr_id = ? AND step = ?", ncrID, stepKey).First(&existing).Error
	var ownerID *uint
	if a.UserID != 0 {
		oid := a.UserID
		ownerID = &oid
	}

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		existing = model.NcrStep{
			NcrID: ncrID, Step: stepKey, Content: content, Conclusion: conclusion,
			OwnerID: ownerID, DueAt: dueAt,
		}
		if err := tx.Create(&existing).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("create step: %w", err)
		}
	case err != nil:
		tx.Rollback()
		return nil, fmt.Errorf("lookup step: %w", err)
	default:
		existing.Content = content
		existing.Conclusion = conclusion
		existing.DueAt = dueAt
		if ownerID != nil {
			existing.OwnerID = ownerID
		}
		if err := tx.Save(&existing).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("save step: %w", err)
		}
	}

	// Mark complete only when content is non-empty AND required-field validation
	// passes. Validators read within the same tx so they see the latest state.
	if content != "" {
		var ncr model.Ncr
		if err := tx.First(&ncr, ncrID).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, service.ErrNcrNotFound
			}
			return nil, fmt.Errorf("lookup ncr: %w", err)
		}
		if req, ok := RequiredFields[stepKey]; ok {
			if vErr := req.Validate(ctx, tx, &ncr); vErr != nil {
				tx.Rollback()
				return nil, vErr
			}
		}
		now := time.Now()
		existing.CompletedAt = &now
		if err := tx.Save(&existing).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("save step completed_at: %w", err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit step: %w", err)
	}
	return &existing, nil
}

func normalizeNcrPaging(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}