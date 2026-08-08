package material_test

// WR-03 回归测试：ListAlts 在零下游行时必须返 `[]model.MaterialAlt{}`（非 nil），
// 保证 JSON 编码为 `[]` 而非 `null`。`listUpstreamAltsUnchecked` 已有 5 行下
// 的归一化（listUpstreamAlts 测覆盖），这里镜像覆盖 downstream 路径与
// 「双零」复合用例，并断言 `json.Marshal` 字节以 `[` 开头。

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	materialsvc "github.com/CPIC/promgr/internal/service/material"
)

// TestListAlts_EmptyDownstreamIsNotNil 验证零下游行时：
//   1) downstream 是非 nil 空切片（len 0，可 range 不会 panic）
//   2) JSON 编码为 `[]`（不出现 `null`）
//   3) 上游非空时（ListUpstreamAlts 测已覆盖空切片）也保持非 nil
func TestListAlts_EmptyDownstreamIsNotNil(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	a := adminActor(t, gdb)
	ctx := context.Background()

	// 创建一个孤立物料：既无 downstream 也无 upstream
	lonely := createTestMaterial(t, gdb, "T-LIST-LONELY", "孤独物料", model.LifecycleMassProduction)
	down, up, err := svc.ListAlts(ctx, a, lonely.ID)
	require.NoError(t, err)

	// 1) 非 nil 且 len 0
	require.NotNil(t, down, "downstream 应是空切片而非 nil（WR-03 修复点）")
	assert.Len(t, down, 0)
	require.NotNil(t, up, "upstream 应是空切片而非 nil")
	assert.Len(t, up, 0)

	// 2) JSON 编码以 `[` 开头（不允许 `null`）
	downJSON, err := json.Marshal(down)
	require.NoError(t, err)
	assert.Equal(t, "[]", string(downJSON), "downstream JSON 必须为 [] 而非 null")

	upJSON, err := json.Marshal(up)
	require.NoError(t, err)
	assert.Equal(t, "[]", string(upJSON), "upstream JSON 必须为 [] 而非 null")

	// 3) 复合信封（模拟 handler envelope.Data 编码）—— 验证嵌在结构体里也对
	type listResp struct {
		Downstream []model.MaterialAlt `json:"downstream"`
		Upstream   []model.Material    `json:"upstream"`
	}
	resp := listResp{Downstream: down, Upstream: up}
	respJSON, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.Contains(t, string(respJSON), `"downstream":[]`,
		"复合信封中 downstream 也必须 []，不应为 null：%s", string(respJSON))
	assert.Contains(t, string(respJSON), `"upstream":[]`,
		"复合信封中 upstream 也必须 []：%s", string(respJSON))
}
