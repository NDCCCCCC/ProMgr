package material_test

// 04-02 alt service 单测：BFS 环检测（A→B→A 拒收）+ condition 必填 + RBAC + self 拒收
// + upstream 反向查询 + downstream/upstream 合返 + 删除。
//
// setup 用直接 DB 插入（不依赖被测方法），仅对被测方法调 service。

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	materialsvc "github.com/CPIC/promgr/internal/service/material"
)

// insertAlt 直接 DB 插入一条替代关系（绕过 AddAlt 的环检测，用于 setup）。
func insertAlt(t *testing.T, gdb *gorm.DB, srcID, dstID uint, altType model.AltType, cond string) *model.MaterialAlt {
	t.Helper()
	alt := model.MaterialAlt{
		MaterialID:    srcID,
		AltMaterialID: dstID,
		AltType:       altType,
		Condition:     cond,
		Verified:      true,
	}
	require.NoError(t, gdb.Create(&alt).Error)
	return &alt
}

// TestAddAlt_CycleRejected 验证 A→B 已存时，加 B→A 触发 BFS 环检测 → ErrAltCycle。
//
// 算法：detectCycleBeforeAdd(src=B, dst=A) BFS from A 沿 material_id→alt_material_id；
// A 的出边含 A→B，故 B(src) 可达 → 加 B→A 闭合环 → 拒收。
func TestAddAlt_CycleRejected(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	a := createTestMaterial(t, gdb, "T-ALT-A", "替代A", model.LifecycleMassProduction)
	b := createTestMaterial(t, gdb, "T-ALT-B", "替代B", model.LifecycleMassProduction)
	insertAlt(t, gdb, a.ID, b.ID, model.AltTypeFull, "") // A→B 已存

	// 尝试 B→A → 闭合环 → ErrAltCycle
	_, err := svc.AddAlt(ctx, admin, b.ID, a.ID, model.AltTypeFull, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrAltCycle), "B→A 成环 → service.ErrAltCycle（code=10032）")
	assert.True(t, errors.Is(err, materialsvc.ErrAltCycle), "re-export 同值也命中 material.ErrAltCycle")

	// 确认未写入 B→A
	var count int64
	require.NoError(t, gdb.Model(&model.MaterialAlt{}).
		Where("material_id = ? AND alt_material_id = ?", b.ID, a.ID).Count(&count).Error)
	assert.EqualValues(t, 0, count, "环检测拒收：未写入 B→A")
}

// TestAddAlt_ConditionRequiresNote 验证 alt_type=condition 时 condition 必填非空。
func TestAddAlt_ConditionRequiresNote(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	a := createTestMaterial(t, gdb, "T-ALT-COND-A", "条件A", model.LifecycleMassProduction)
	c := createTestMaterial(t, gdb, "T-ALT-COND-C", "条件C", model.LifecycleMassProduction)

	// condition 空白 → ErrValidation
	_, err := svc.AddAlt(ctx, admin, a.ID, c.ID, model.AltTypeCondition, "")
	assert.True(t, errors.Is(err, service.ErrValidation), "condition 空白 → ErrValidation")

	// condition 非空 → OK
	alt, err := svc.AddAlt(ctx, admin, a.ID, c.ID, model.AltTypeCondition, "需降额 20%")
	require.NoError(t, err)
	assert.Equal(t, "需降额 20%", alt.Condition)
}

// TestAddAlt_NoPerm 验证 viewer（无 alt:write）→ ErrForbidden；tester（有）→ OK。
func TestAddAlt_NoPerm(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	viewer := viewerActor(t, gdb)
	tester := testerActor(t, gdb)

	a := createTestMaterial(t, gdb, "T-ALT-PERM-A", "权限A", model.LifecycleMassProduction)
	b := createTestMaterial(t, gdb, "T-ALT-PERM-B", "权限B", model.LifecycleMassProduction)

	_, err := svc.AddAlt(ctx, viewer, a.ID, b.ID, model.AltTypeFull, "")
	assert.True(t, errors.Is(err, service.ErrForbidden), "viewer AddAlt → ErrForbidden")

	_, err = svc.AddAlt(ctx, tester, a.ID, b.ID, model.AltTypeFull, "")
	assert.NoError(t, err, "tester（有 alt:write）AddAlt → OK")
}

// TestAddAlt_SelfRejected 验证 src==dst → ErrValidation。
func TestAddAlt_SelfRejected(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	a := createTestMaterial(t, gdb, "T-ALT-SELF-A", "自身A", model.LifecycleMassProduction)

	_, err := svc.AddAlt(ctx, admin, a.ID, a.ID, model.AltTypeFull, "")
	assert.True(t, errors.Is(err, service.ErrValidation), "src==dst → ErrValidation")
}

// TestListUpstreamAlts 验证反向查询：给定 B（被 A 替代）→ 返 [A]；无上游 → 空切片（非 nil）。
func TestListUpstreamAlts(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	a := createTestMaterial(t, gdb, "T-UP-A", "上游A", model.LifecycleMassProduction)
	b := createTestMaterial(t, gdb, "T-UP-B", "上游B", model.LifecycleMassProduction)
	c := createTestMaterial(t, gdb, "T-UP-C", "上游C", model.LifecycleMassProduction)
	d := createTestMaterial(t, gdb, "T-UP-D", "上游D无上游", model.LifecycleMassProduction)
	insertAlt(t, gdb, a.ID, b.ID, model.AltTypeFull, "") // A→B
	insertAlt(t, gdb, a.ID, c.ID, model.AltTypeFull, "") // A→C

	upB, err := svc.ListUpstreamAlts(ctx, admin, b.ID)
	require.NoError(t, err)
	require.Len(t, upB, 1)
	assert.Equal(t, a.ID, upB[0].ID, "B 的上游 = [A]")

	upC, err := svc.ListUpstreamAlts(ctx, admin, c.ID)
	require.NoError(t, err)
	require.Len(t, upC, 1)
	assert.Equal(t, a.ID, upC[0].ID, "C 的上游 = [A]")

	upD, err := svc.ListUpstreamAlts(ctx, admin, d.ID)
	require.NoError(t, err)
	assert.NotNil(t, upD, "无上游返空切片（非 nil）")
	assert.Empty(t, upD)
}

// TestListAlts_DownstreamAndUpstream 验证合返 {downstream, upstream}（D-08 同显）。
func TestListAlts_DownstreamAndUpstream(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	a := createTestMaterial(t, gdb, "T-BO-A", "合返A", model.LifecycleMassProduction)
	b := createTestMaterial(t, gdb, "T-BO-B", "合返B", model.LifecycleMassProduction)
	c := createTestMaterial(t, gdb, "T-BO-C", "合返C", model.LifecycleMassProduction)
	insertAlt(t, gdb, a.ID, b.ID, model.AltTypeFull, "") // A→B
	insertAlt(t, gdb, a.ID, c.ID, model.AltTypeFull, "") // A→C

	// B：downstream 空（B 无正向替代），upstream=[A]
	downB, upB, err := svc.ListAlts(ctx, admin, b.ID)
	require.NoError(t, err)
	assert.Empty(t, downB, "B 无下游")
	require.Len(t, upB, 1)
	assert.Equal(t, a.ID, upB[0].ID, "B 的 upstream = [A]")

	// A：downstream=[B,C]，upstream 空
	downA, upA, err := svc.ListAlts(ctx, admin, a.ID)
	require.NoError(t, err)
	assert.Len(t, downA, 2, "A 的 downstream = [B,C]")
	assert.Empty(t, upA, "A 无上游")
}

// TestDeleteAlt 验证删除：admin 删成功；不存在 → ErrNotFound；viewer → ErrForbidden。
func TestDeleteAlt(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)
	viewer := viewerActor(t, gdb)

	a := createTestMaterial(t, gdb, "T-DEL-A", "删A", model.LifecycleMassProduction)
	b := createTestMaterial(t, gdb, "T-DEL-B", "删B", model.LifecycleMassProduction)
	alt := insertAlt(t, gdb, a.ID, b.ID, model.AltTypeFull, "")

	// viewer → Forbidden（PermMaterialDelete admin only）
	err := svc.DeleteAlt(ctx, viewer, alt.ID)
	assert.True(t, errors.Is(err, service.ErrForbidden), "viewer DeleteAlt → ErrForbidden")

	// admin 删成功
	require.NoError(t, svc.DeleteAlt(ctx, admin, alt.ID))
	var count int64
	require.NoError(t, gdb.Model(&model.MaterialAlt{}).Where("id = ?", alt.ID).Count(&count).Error)
	assert.EqualValues(t, 0, count, "删除后行消失")

	// 再删同一 id → NotFound
	err = svc.DeleteAlt(ctx, admin, alt.ID)
	assert.True(t, errors.Is(err, service.ErrNotFound), "二次删 → ErrNotFound")
}
