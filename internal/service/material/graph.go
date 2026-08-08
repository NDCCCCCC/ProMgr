package material

// RED stubs — graph.go（关系图谱服务端 BFS 聚合 + 50 节点硬上限）。
//
// 完整实现在 GREEN 阶段替换；此处仅保留类型 + 方法签名，返回非哨兵错误让测试断言失败。

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
)

// GraphMaxNodes 是关系图谱的节点硬上限（D-24，T-DOS 缓解）。
const GraphMaxNodes = 50

// GraphNode 是图谱节点（material 或 supplier），前端按 NodeType 着色。
type GraphNode struct {
	ID        uint
	Code      string
	Name      string
	Lifecycle string // 仅 material 节点有意义
	IsAVL     bool   // 仅 supplier 节点有意义
	IsCenter  bool
	NodeType  string // "material" | "supplier"
}

// GraphEdge 是图谱边。Type ∈ {"supplier","alt"}；Label 为中文展示。
type GraphEdge struct {
	Source uint
	Target uint
	Type   string
	Label  string
}

// AggregateGraph 服务端 BFS 聚合 center 周围 depth 层的 nodes/edges。
func (s *Service) AggregateGraph(ctx context.Context, a actor.Actor, centerID uint, depth uint) ([]GraphNode, []GraphEdge, error) {
	return nil, nil, errNotImplemented
}
