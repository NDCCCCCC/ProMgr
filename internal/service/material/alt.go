package material

// RED stubs — alt.go（替代料关系：downstream + upstream + BFS 环检测 + 删除）。
//
// 完整实现在 GREEN 阶段替换；此处仅保留方法签名，返回非哨兵错误让测试断言失败。

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ListAlts 返该物料的下游替代（正向）+ 上游替代（谁替代了该物料，D-08 反向查询）。
func (s *Service) ListAlts(ctx context.Context, a actor.Actor, materialID uint) (downstream []model.MaterialAlt, upstream []model.Material, err error) {
	return nil, nil, errNotImplemented
}

// ListUpstreamAlts 返「谁替代了该物料」（MaterialAlt.alt_material_id = materialID 的 src）。
func (s *Service) ListUpstreamAlts(ctx context.Context, a actor.Actor, materialID uint) ([]model.Material, error) {
	return nil, errNotImplemented
}

// AddAlt 新建替代关系（GREEN 实现含 BFS 环检测）。
func (s *Service) AddAlt(ctx context.Context, a actor.Actor, srcID, dstID uint, altType model.AltType, condition string) (*model.MaterialAlt, error) {
	return nil, errNotImplemented
}

// DeleteAlt 删除替代关系（admin only，挂 PermMaterialDelete）。
func (s *Service) DeleteAlt(ctx context.Context, a actor.Actor, altID uint) error {
	return errNotImplemented
}
