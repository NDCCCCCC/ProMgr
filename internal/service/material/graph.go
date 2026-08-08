package material

// graph.go —— 关系图谱服务端 BFS 聚合子域（MAT-08），挂 04-01 的 material.Service。
//
// 关键不变量（D-24 / T-04-DOS-GRAPH / Pitfall #3）：
//   - depth 收敛 [1,3]：depth<1→默认 2，depth>3→max 3，避免深递归 DoS；
//   - 节点硬上限 50：每层 BFS 末 `if len(visited) > GraphMaxNodes return ErrGraphTooLarge`，
//     **立即返不 silent drop**（用户须知道为何空，前端 04-03 走 el-empty 提示）；
//   - 服务端一次返 {nodes,edges} 防客户端 N+1 调用（D-07）。
//
// 架构不变量 #4：不引 gin/net/http。

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// GraphMaxNodes 是关系图谱的节点硬上限（D-24，T-DOS 缓解）。
const GraphMaxNodes = 50

// GraphNode 是图谱节点（material 或 supplier），前端按 NodeType 着色与选图标。
// Lifecycle 仅 material 节点有意义；IsAVL 仅 supplier 节点有意义。
type GraphNode struct {
	ID        uint
	Code      string
	Name      string
	Lifecycle string
	IsAVL     bool
	IsCenter  bool
	NodeType  string // "material" | "supplier"
}

// GraphEdge 是图谱边。Type ∈ {"supplier","alt"}；Label 为中文展示（主供/完全替代/...）。
type GraphEdge struct {
	Source uint
	Target uint
	Type   string
	Label  string
}

// AggregateGraph 服务端 BFS 聚合 center 周围 depth 层的 nodes/edges。
// 权限 material:read（全员，含 graph）。
func (s *Service) AggregateGraph(ctx context.Context, a actor.Actor, centerID uint, depth uint) ([]GraphNode, []GraphEdge, error) {
	if !a.HasPerm(model.PermMaterialRead) {
		return nil, nil, service.ErrForbidden
	}
	// depth 收敛（T-DOS 缓解）
	switch {
	case depth < 1:
		depth = 2 // 默认
	case depth > 3:
		depth = 3 // max
	}

	var center model.Material
	if err := s.DB.WithContext(ctx).First(&center, centerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, service.ErrNotFound
		}
		return nil, nil, fmt.Errorf("lookup center material: %w", err)
	}

	nodesMap := map[uint]*GraphNode{
		centerID: {
			ID: center.ID, Code: center.Code, Name: center.Name,
			Lifecycle: string(center.Lifecycle), IsCenter: true, NodeType: "material",
		},
	}
	visited := map[uint]bool{centerID: true}
	queue := []uint{centerID}
	edges := []GraphEdge{}

	for d := uint(0); d < depth; d++ {
		next := []uint{}
		for _, u := range queue {
			// 扩展 suppliers
			var msList []model.MaterialSupplier
			if err := s.DB.WithContext(ctx).Where("material_id = ?", u).Find(&msList).Error; err != nil {
				return nil, nil, fmt.Errorf("load suppliers of %d: %w", u, err)
			}
			for _, ms := range msList {
				label := ""
				if ms.IsPrimary {
					label = "主供"
				}
				edges = append(edges, GraphEdge{Source: u, Target: ms.SupplierID, Type: "supplier", Label: label})
				if !visited[ms.SupplierID] {
					visited[ms.SupplierID] = true
					var sup model.Supplier
					if err := s.DB.WithContext(ctx).First(&sup, ms.SupplierID).Error; err == nil {
						nodesMap[ms.SupplierID] = &GraphNode{
							ID: sup.ID, Code: sup.Code, Name: sup.Name,
							IsAVL: sup.IsAVL, NodeType: "supplier",
						}
					}
					next = append(next, ms.SupplierID)
				}
			}
			// 扩展 forward alts
			var alts []model.MaterialAlt
			if err := s.DB.WithContext(ctx).Where("material_id = ?", u).Find(&alts).Error; err != nil {
				return nil, nil, fmt.Errorf("load alts of %d: %w", u, err)
			}
			for _, alt := range alts {
				edges = append(edges, GraphEdge{Source: u, Target: alt.AltMaterialID, Type: "alt", Label: altLabel(alt.AltType, alt.Condition)})
				if !visited[alt.AltMaterialID] {
					visited[alt.AltMaterialID] = true
					var m model.Material
					if err := s.DB.WithContext(ctx).First(&m, alt.AltMaterialID).Error; err == nil {
						nodesMap[alt.AltMaterialID] = &GraphNode{
							ID: m.ID, Code: m.Code, Name: m.Name,
							Lifecycle: string(m.Lifecycle), NodeType: "material",
						}
					}
					next = append(next, alt.AltMaterialID)
				}
			}
		}
		queue = next
		// 节点硬上限 50（D-24/T-DOS，每层末检查，立即返不 silent drop）
		if len(visited) > GraphMaxNodes {
			return nil, nil, service.ErrGraphTooLarge
		}
	}

	nodes := make([]GraphNode, 0, len(nodesMap))
	for _, n := range nodesMap {
		nodes = append(nodes, *n)
	}
	return nodes, edges, nil
}

// altLabel 把 AltType + condition 映射为中文展示。
func altLabel(t model.AltType, condition string) string {
	switch t {
	case model.AltTypeFull:
		return "完全替代"
	case model.AltTypeCondition:
		if condition != "" {
			return "条件替代·" + condition
		}
		return "条件替代"
	case model.AltTypeOneWay:
		return "单向替代"
	}
	return ""
}
