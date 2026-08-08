package material_test

// 04-02 graph service 单测：depth=2 happy + >50 节点 ErrGraphTooLarge + depth 收敛 + 无权限。
//
// setup 用直接 DB 插入（不依赖被测方法），仅对被测方法调 service。

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	materialsvc "github.com/CPIC/promgr/internal/service/material"
)

// containsNode 断言 nodes 含指定 ID。
func containsNode(t *testing.T, nodes []materialsvc.GraphNode, id uint, why string) {
	t.Helper()
	for _, n := range nodes {
		if n.ID == id {
			return
		}
	}
	t.Errorf("nodes 未含 %s id=%d；实际 %+v", why, id, nodeIDs(nodes))
}

func nodeIDs(nodes []materialsvc.GraphNode) []uint {
	ids := make([]uint, 0, len(nodes))
	for _, n := range nodes {
		ids = append(ids, n.ID)
	}
	return ids
}

// containsEdge 断言 edges 含 (source,target,type)。
func containsEdge(t *testing.T, edges []materialsvc.GraphEdge, source, target uint, etype string) {
	t.Helper()
	for _, e := range edges {
		if e.Source == source && e.Target == target && e.Type == etype {
			return
		}
	}
	t.Errorf("edges 未含 (%d→%d,type=%s)", source, target, etype)
}

// TestAggregateGraph_Depth2 验证服务端 BFS 聚合：center + 2 suppliers + 1 alt(→N) + N 的 1 supplier。
func TestAggregateGraph_Depth2(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	center := createTestMaterial(t, gdb, "T-GR-CENTER", "图谱中心", model.LifecycleLTB)
	s1 := createTestSupplier(t, gdb, "T-GR-S1", "图谱供一", true)
	s2 := createTestSupplier(t, gdb, "T-GR-S2", "图谱供二", false)
	n := createTestMaterial(t, gdb, "T-GR-N", "图谱邻居N", model.LifecycleMassProduction)
	s3 := createTestSupplier(t, gdb, "T-GR-S3", "图谱供三", true)
	linkSupplier(t, gdb, center.ID, s1.ID, true)
	linkSupplier(t, gdb, center.ID, s2.ID, false)
	insertAlt(t, gdb, center.ID, n.ID, model.AltTypeFull, "")
	linkSupplier(t, gdb, n.ID, s3.ID, true)

	nodes, edges, err := svc.AggregateGraph(ctx, admin, center.ID, 2)
	require.NoError(t, err)

	// 节点：center(IsCenter) + S1 + S2 + N + S3（≥5）
	containsNode(t, nodes, center.ID, "center")
	containsNode(t, nodes, s1.ID, "supplier S1")
	containsNode(t, nodes, s2.ID, "supplier S2")
	containsNode(t, nodes, n.ID, "neighbor material N")
	containsNode(t, nodes, s3.ID, "N's supplier S3")
	assert.GreaterOrEqual(t, len(nodes), 5)
	// center 节点 IsCenter==true 且 Lifecycle 字段就位
	for _, nd := range nodes {
		if nd.ID == center.ID {
			assert.True(t, nd.IsCenter, "center IsCenter==true")
			assert.Equal(t, string(model.LifecycleLTB), nd.Lifecycle, "center Lifecycle 字段就位")
		}
	}

	// 边：(center,S1,supplier) (center,S2,supplier) (center,N,alt) (N,S3,supplier)
	containsEdge(t, edges, center.ID, s1.ID, "supplier")
	containsEdge(t, edges, center.ID, s2.ID, "supplier")
	containsEdge(t, edges, center.ID, n.ID, "alt")
	containsEdge(t, edges, n.ID, s3.ID, "supplier")
}

// TestAggregateGraph_TooLarge 验证节点硬上限 50：构造 >50 节点 → ErrGraphTooLarge（不 silent drop）。
func TestAggregateGraph_TooLarge(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	center := createTestMaterial(t, gdb, "T-GR-BIG-CENTER", "超大中心", model.LifecycleMassProduction)
	// 加 51 条独立 forward alt（center→Ai），center+51 = 52 节点 > 50
	for i := 0; i < 51; i++ {
		ai := &model.Material{Code: fmt.Sprintf("T-GR-BIG-A-%d", i), Name: "超大邻", Lifecycle: model.LifecycleMassProduction}
		require.NoError(t, gdb.Create(ai).Error)
		insertAlt(t, gdb, center.ID, ai.ID, model.AltTypeFull, "")
	}

	nodes, edges, err := svc.AggregateGraph(ctx, admin, center.ID, 2)
	assert.Nil(t, nodes, "超限 → 不返数据（不 silent drop 空集）")
	assert.Nil(t, edges)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrGraphTooLarge), ">50 节点 → ErrGraphTooLarge（code=10033）")
	assert.True(t, errors.Is(err, materialsvc.ErrGraphTooLarge), "re-export 同值命中")
}

// TestAggregateGraph_DepthClamped 验证 depth=0/5 收敛到合法范围（[1,3]），不 panic 不报错。
func TestAggregateGraph_DepthClamped(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	center := createTestMaterial(t, gdb, "T-GR-CLAMP-CENTER", "收敛中心", model.LifecycleMassProduction)
	s := createTestSupplier(t, gdb, "T-GR-CLAMP-S", "收敛供", true)
	linkSupplier(t, gdb, center.ID, s.ID, true)

	for _, depth := range []uint{0, 5} {
		nodes, _, err := svc.AggregateGraph(ctx, admin, center.ID, depth)
		require.NoError(t, err, "depth=%d 不应报错", depth)
		assert.GreaterOrEqual(t, len(nodes), 1, "depth=%d 至少返 center 节点", depth)
		containsNode(t, nodes, center.ID, "center")
	}
}

// TestAggregateGraph_ForbiddenActor 验证无 material:read 的 actor → ErrForbidden。
func TestAggregateGraph_ForbiddenActor(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()

	center := createTestMaterial(t, gdb, "T-GR-FORB-CENTER", "权限中心", model.LifecycleMassProduction)
	noRead := actor.FromPerms(99, "nobody", model.RoleViewer, []string{model.PermBoardRead})

	_, _, err := svc.AggregateGraph(ctx, noRead, center.ID, 2)
	assert.True(t, errors.Is(err, service.ErrForbidden), "无 material:read → ErrForbidden")
}
