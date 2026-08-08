package material

// alt.go —— 替代料关系子域（MAT-07），挂 04-01 的 material.Service。
//
// 关键算法（BFS 环检测，T-04-ALT-CYCLE / Pitfall #9）：
// AddAlt(src, dst) 在 INSERT 前必跑 detectCycleBeforeAdd(src, dst)。
// 算法 BFS **from dst** 沿 MaterialAlt.material_id→alt_material_id 边；若 src 可达则
// dst→...→src 路径已存在，加 src→dst 会闭合环 → 拒收 ErrAltCycle(code=10032)。
//
// 方向选型说明：04-PATTERNS.md §alt.go 的 bfsReachable 草图（BFS from src 找 dst）仅对 2 节点
// 环偶然成立，对 3+ 节点环 A→B→C→A 漏检；本实现用 BFS from dst 找 src ——「加 src→dst 闭合环」
// 当且仅当 dst 已能到 src，通用正确。
//
// D-08：DB 存 A→B 单向；UI 同显 B 的 upstream（谁替代 B），由 ListUpstreamAlts 反向查询。
//
// 架构不变量 #4：不引 gin/net/http。

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ListAlts 返该物料的下游替代（正向 MaterialAlt.material_id=materialID）+ 上游替代
// （谁替代了该物料，D-08 反向查询 alt_material_id=materialID）。
//
// 零行时 downstream / upstream 均为空切片（`[]`）而非 nil —— JSON 编码必须为
// `[]` 而非 `null`，与 listUpstreamAltsUnchecked 5 行下的归一化保持一致。
func (s *Service) ListAlts(ctx context.Context, a actor.Actor, materialID uint) (downstream []model.MaterialAlt, upstream []model.Material, err error) {
	if !a.HasPerm(model.PermMaterialRead) {
		return nil, nil, service.ErrForbidden
	}
	if err := s.DB.WithContext(ctx).
		Preload("AltMaterial").
		Where("material_id = ?", materialID).
		Order("id ASC").
		Find(&downstream).Error; err != nil {
		return nil, nil, fmt.Errorf("list downstream alts: %w", err)
	}
	if downstream == nil {
		downstream = []model.MaterialAlt{}
	}
	upstream, err = s.listUpstreamAltsUnchecked(ctx, materialID)
	if err != nil {
		return nil, nil, err
	}
	if upstream == nil {
		upstream = []model.Material{}
	}
	return downstream, upstream, nil
}

// ListUpstreamAlts 返「谁替代了该物料」（MaterialAlt.alt_material_id=materialID 的 src 物料）。
// 权限 material:read。无上游返空切片（非 nil）。
func (s *Service) ListUpstreamAlts(ctx context.Context, a actor.Actor, materialID uint) ([]model.Material, error) {
	if !a.HasPerm(model.PermMaterialRead) {
		return nil, service.ErrForbidden
	}
	return s.listUpstreamAltsUnchecked(ctx, materialID)
}

// listUpstreamAltsUnchecked 反向查询上游物料（无权限校验，供 ListAlts 复用）。
func (s *Service) listUpstreamAltsUnchecked(ctx context.Context, materialID uint) ([]model.Material, error) {
	var rows []model.MaterialAlt
	if err := s.DB.WithContext(ctx).
		Where("alt_material_id = ?", materialID).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list upstream alts: %w", err)
	}
	if len(rows) == 0 {
		return []model.Material{}, nil
	}
	srcIDs := make([]uint, 0, len(rows))
	for _, r := range rows {
		srcIDs = append(srcIDs, r.MaterialID)
	}
	var mats []model.Material
	if err := s.DB.WithContext(ctx).Where("id IN ?", srcIDs).Find(&mats).Error; err != nil {
		return nil, fmt.Errorf("list upstream materials: %w", err)
	}
	return mats, nil
}

// AddAlt 新建替代关系（src→dst）。权限 material:alt:write。
//
// 校验顺序：self 拒收 → condition 必填 → 已存在 → BFS 环检测 → INSERT。
func (s *Service) AddAlt(ctx context.Context, a actor.Actor, srcID, dstID uint, altType model.AltType, condition string) (*model.MaterialAlt, error) {
	if !a.HasPerm(model.PermMaterialAltWrite) {
		return nil, service.ErrForbidden
	}
	if srcID == dstID {
		return nil, service.Validation(map[string]string{
			"alt_material_id": "不能选择物料自身",
		})
	}
	if altType == model.AltTypeCondition && strings.TrimSpace(condition) == "" {
		return nil, service.Validation(map[string]string{
			"condition": "条件替代必须填写备注",
		})
	}
	// 已存在（uniqueIndex 兜底前的可读校验，复用既有 ErrValidation 哨兵，不新建 ErrConflict）
	var existing model.MaterialAlt
	err := s.DB.WithContext(ctx).
		Where("material_id = ? AND alt_material_id = ?", srcID, dstID).
		First(&existing).Error
	if err == nil {
		return nil, service.Validation(map[string]string{
			"alt_material_id": "替代关系已存在",
		})
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("lookup existing alt: %w", err)
	}

	// BFS 环检测（T-TAMPER 缓解）
	cycle, err := s.detectCycleBeforeAdd(ctx, srcID, dstID)
	if err != nil {
		return nil, err
	}
	if cycle {
		return nil, service.ErrAltCycle
	}

	alt := model.MaterialAlt{
		MaterialID:    srcID,
		AltMaterialID: dstID,
		AltType:       altType,
		Condition:     condition,
		Verified:      false,
	}
	if err := s.DB.WithContext(ctx).Create(&alt).Error; err != nil {
		return nil, fmt.Errorf("create alt: %w", err)
	}
	return &alt, nil
}

// DeleteAlt 删除替代关系。权限 material:delete（admin only，与 DELETE /alts/:id 路由同码）。
func (s *Service) DeleteAlt(ctx context.Context, a actor.Actor, altID uint) error {
	if !a.HasPerm(model.PermMaterialDelete) {
		return service.ErrForbidden
	}
	var alt model.MaterialAlt
	if err := s.DB.WithContext(ctx).First(&alt, altID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNotFound
		}
		return fmt.Errorf("lookup alt: %w", err)
	}
	if err := s.DB.WithContext(ctx).Delete(&alt).Error; err != nil {
		return fmt.Errorf("delete alt: %w", err)
	}
	return nil
}

// detectCycleBeforeAdd 判断「加 src→dst 边后是否成环」。
//
// 算法：BFS **from dst** 沿 MaterialAlt.material_id→alt_material_id 边；若 src 可达，
// 则 dst→...→src 路径已存在，加 src→dst 闭合环 → 返 true。
func (s *Service) detectCycleBeforeAdd(ctx context.Context, src, dst uint) (bool, error) {
	visited := map[uint]bool{dst: true}
	queue := []uint{dst}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		if u == src {
			return true, nil
		}
		var children []model.MaterialAlt
		if err := s.DB.WithContext(ctx).
			Where("material_id = ?", u).
			Find(&children).Error; err != nil {
			return false, fmt.Errorf("lookup alt children for cycle detection: %w", err)
		}
		for _, ch := range children {
			if !visited[ch.AltMaterialID] {
				visited[ch.AltMaterialID] = true
				queue = append(queue, ch.AltMaterialID)
			}
		}
	}
	return false, nil
}
