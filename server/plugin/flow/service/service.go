package service

import (
	"errors"
	"fmt"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/flow/model"
	flowReq "github.com/koomx/feking/server/plugin/flow/model/request"
	"github.com/gofrs/uuid/v5"
	"gorm.io/gorm"
	"strings"
)

type FlowService struct {
}

// CreateFlow 创建流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) CreateFlow(flow *model.Flow) (err error) {
	flow.UUID, _ = uuid.NewV4()
	err = global.GVA_DB.Create(flow).Error
	return err
}

// DeleteFlow 删除流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) DeleteFlow(ID string) (err error) {
	err = global.GVA_DB.Delete(&model.Flow{}, "id = ?", ID).Error
	return err
}

// DeleteFlowByIds 批量删除流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) DeleteFlowByIds(IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]model.Flow{}, "id in ?", IDs).Error
	return err
}

// UpdateFlow 更新流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) UpdateFlow(flow model.Flow) (err error) {
	err = global.GVA_DB.Model(&model.Flow{}).Where("id = ?", flow.ID).Updates(&flow).Error
	return err
}

// GetFlow 根据ID获取流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) GetFlow(ID string, uuid string) (flow model.Flow, err error) {
	db := global.GVA_DB.Model(&model.Flow{})

	if ID != "" {
		db = db.Where("id = ?", ID)
	}

	if uuid != "" {
		db = db.Or("uuid = ?", uuid)
	}

	err = db.First(&flow).Error
	return
}

func (flowService *FlowService) FindGraph(uuid string) (graph model.Graph, err error) {
	err = global.GVA_DB.Preload("Nodes").
		Preload("Nodes.Data").
		Preload("Edges").
		Preload("Edges.Data").
		Preload("Edges.Source").
		Preload("Edges.Target").
		First(&graph, "flow_uuid = ?", uuid).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = nil
		}
		return
	}
	return
}

func (flowService *FlowService) SaveGraph(graph model.Graph) (err error) {
	if err = flowService.validateGraph(graph); err != nil {
		return err
	}
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var g model.Graph
		ferr := tx.Preload("Nodes").
			Preload("Nodes.Data").
			Preload("Edges").
			Preload("Edges.Data").
			Preload("Edges.Source").
			Preload("Edges.Target").First(&g, "flow_uuid = ?", graph.FlowUUID).Error
		if ferr != nil {
			tx = tx.Unscoped().Session(&gorm.Session{NewDB: true})
			txErr := tx.Create(&graph).Error
			return txErr
		}
		tx = tx.Unscoped().Session(&gorm.Session{NewDB: true})
		txErr := tx.Delete(&g).Error
		if txErr != nil {
			return txErr
		}

		var NodeIds []string
		for _, node := range g.Nodes {
			NodeIds = append(NodeIds, node.ID)
		}
		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Node{}, "id in ?", NodeIds).Error
		if txErr != nil {
			return txErr
		}

		var EdgeIds []string
		var SourceIDS []string
		var TargetIDS []string
		for _, edge := range g.Edges {
			EdgeIds = append(EdgeIds, edge.ID)
			if edge.Source != nil {
				SourceIDS = append(SourceIDS, edge.Source.EdgeID)
			}
			if edge.Target != nil {
				TargetIDS = append(TargetIDS, edge.Target.EdgeID)
			}
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Edge{}, "graph_id = ?", g.ID).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Source{}, "edge_id in ?", SourceIDS).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Target{}, "edge_id in ?", TargetIDS).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.EdgeData{}, "edge_id in ?", EdgeIds).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.NodeData{}, "node_id in ?", NodeIds).Error
		if txErr != nil {
			return txErr
		}

		return tx.Create(&graph).Error
	})
}

func (flowService *FlowService) validateGraph(graph model.Graph) error {
	if strings.TrimSpace(graph.FlowUUID) == "" {
		return errors.New("流程UUID不能为空")
	}
	if len(graph.Nodes) == 0 {
		return errors.New("流程图至少需要一个节点")
	}

	nodeMap := map[string]model.Node{}
	startCount := 0
	endCount := 0
	for _, node := range graph.Nodes {
		nodeID := strings.TrimSpace(node.ID)
		if nodeID == "" {
			return errors.New("存在空节点ID")
		}
		if _, ok := nodeMap[nodeID]; ok {
			return fmt.Errorf("节点ID重复[%s]", nodeID)
		}
		nodeMap[nodeID] = node
		if node.Shape == model.START_NODE {
			startCount++
		}
		if model.IsEndNodeShape(node.Shape) {
			endCount++
		}
	}
	if startCount == 0 {
		return errors.New("流程图缺少开始节点")
	}
	if startCount > 1 {
		return errors.New("流程图存在多个开始节点")
	}
	if endCount == 0 {
		return errors.New("流程图至少需要一个结束节点")
	}

	outgoing := map[string][]model.Edge{}
	incoming := map[string][]model.Edge{}
	edgeIDSet := map[string]struct{}{}
	for _, edge := range graph.Edges {
		edgeID := strings.TrimSpace(edge.ID)
		if edgeID == "" {
			return errors.New("存在空连线ID")
		}
		if _, ok := edgeIDSet[edgeID]; ok {
			return fmt.Errorf("连线ID重复[%s]", edgeID)
		}
		edgeIDSet[edgeID] = struct{}{}

		if edge.Source == nil || edge.Target == nil {
			return fmt.Errorf("连线[%s]缺少起点或终点", edgeID)
		}
		sourceID := strings.TrimSpace(edge.Source.Cell)
		targetID := strings.TrimSpace(edge.Target.Cell)
		if sourceID == "" || targetID == "" {
			return fmt.Errorf("连线[%s]的起点或终点为空", edgeID)
		}
		if _, ok := nodeMap[sourceID]; !ok {
			return fmt.Errorf("连线[%s]引用了不存在的起点[%s]", edgeID, sourceID)
		}
		if _, ok := nodeMap[targetID]; !ok {
			return fmt.Errorf("连线[%s]引用了不存在的终点[%s]", edgeID, targetID)
		}
		outgoing[sourceID] = append(outgoing[sourceID], edge)
		incoming[targetID] = append(incoming[targetID], edge)
	}

	for nodeID, node := range nodeMap {
		edges := outgoing[nodeID]
		switch node.Shape {
		case model.END_NODE, model.END_SUCCESS_NODE, model.END_FAIL_NODE:
			if len(edges) > 0 {
				return fmt.Errorf("结束节点[%s]不能有出口", nodeID)
			}
		case model.DECISION_NODE:
			if len(edges) == 0 {
				return fmt.Errorf("决策节点[%s]至少需要一个出口", nodeID)
			}
			logicSet := map[string]struct{}{}
			expressionSet := map[string]struct{}{}
			defaultCount := 0
			for _, edge := range edges {
				logic := strings.TrimSpace(edge.Data.Logic)
				expression := strings.TrimSpace(edge.Data.Expression)

				if logic == "" && expression == "" {
					defaultCount++
					continue
				}

				if logic != "" {
					if _, ok := logicSet[logic]; ok {
						return fmt.Errorf("决策节点[%s]存在重复逻辑值[%s]", nodeID, logic)
					}
					logicSet[logic] = struct{}{}
				}
				if expression != "" {
					if err := validateConditionExpression(expression); err != nil {
						return fmt.Errorf("决策节点[%s]分支表达式[%s]不合法: %w", nodeID, expression, err)
					}
					if _, ok := expressionSet[expression]; ok {
						return fmt.Errorf("决策节点[%s]存在重复条件表达式[%s]", nodeID, expression)
					}
					expressionSet[expression] = struct{}{}
				}
			}
			if len(edges) > 1 && defaultCount > 1 {
				return fmt.Errorf("决策节点[%s]最多只能有一个默认分支(逻辑值和表达式都为空)", nodeID)
			}
			if len(edges) > 1 && defaultCount == len(edges) {
				return fmt.Errorf("决策节点[%s]存在多个出口时，至少一个分支需要配置逻辑值或条件表达式", nodeID)
			}
		case model.PARALLEL_NODE:
			// 并行节点允许多个出口
		case model.MERGE_NODE:
			if len(edges) > 1 {
				return fmt.Errorf("合并节点[%s]仅允许一个出口", nodeID)
			}
		default:
			if len(edges) > 1 {
				return fmt.Errorf("节点[%s]存在多个出口，请改用决策节点或并行节点", nodeID)
			}
		}
	}

	return nil
}

// GetFlowInfoList 分页获取流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) GetFlowInfoList(info flowReq.FlowSearch) (list []model.Flow, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&model.Flow{})
	var flows []model.Flow
	// 如果有条件搜索 下方会自动创建搜索语句
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	if info.Name != "" {
		db = db.Where("name LIKE ?", "%"+info.Name+"%")
	}
	if info.UUID != "" {
		db = db.Where("uuid = ?", info.UUID)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&flows).Error
	return flows, total, err
}

// 获取当前节点的前面的所有节点
func (flowService *FlowService) Prev(nodeID string) (prev []model.Node, err error) {
	var targets []model.Target
	err = global.GVA_DB.Find(&targets, "cell = ?", nodeID).Error
	if err != nil {
		return
	}
	var edgeIDS []string
	for _, target := range targets {
		edgeIDS = append(edgeIDS, target.EdgeID)
	}
	var sources []model.Source
	err = global.GVA_DB.Find(&sources, "edge_id in ?", edgeIDS).Error
	if err != nil {
		return
	}
	var cellIDS []string
	for _, source := range sources {
		cellIDS = append(cellIDS, source.Cell)
	}
	var nodes []model.Node
	err = global.GVA_DB.Find(&nodes, "id in ?", cellIDS).Error
	if err != nil {
		return
	}
	for _, node := range nodes {
		prev = append(prev, node)
	}
	return
}

func (flowService *FlowService) Next(nodeID string, logic string) (next []model.NextFlow, err error) {
	var source []model.Source
	err = global.GVA_DB.Find(&source, "cell = ?", nodeID).Error
	var nowNode model.Node
	err = global.GVA_DB.First(&nowNode, "id = ?", nodeID).Error
	if err != nil {
		return
	}

	switch nowNode.Shape {
	case model.PARALLEL_NODE, model.MERGE_NODE:
		// 当前节点是并行节点的话 自动做什么事情
		// 平行节点会根据当前source节点的edgeID去找到下面所有的节点并且返回
		for _, s := range source {
			var target model.Target
			err = global.GVA_DB.First(&target, "edge_id = ?", s.EdgeID).Error
			if err != nil {
				return
			}
			var n model.NextFlow
			n.EdgeID = s.EdgeID
			n.NodeID = target.Cell
			var edge model.Edge
			err = global.GVA_DB.First(&edge, "id = ?", s.EdgeID).Error
			if err != nil {
				return
			}
			n.Edge = edge
			var node model.Node
			err = global.GVA_DB.First(&node, "id = ?", target.Cell).Error
			if err != nil {
				return
			}
			n.Node = node
			next = append(next, n)
		}
	case model.DECISION_NODE:
		// 当前节点是决策节点的话 自动做什么事情
		var edgeIDS []string
		for _, s := range source {
			edgeIDS = append(edgeIDS, s.EdgeID)
		}
		var edges []model.Edge
		err = global.GVA_DB.Preload("Data").Find(&edges, "id in ?", edgeIDS).Error
		var checkEdge model.Edge
		for _, edge := range edges {
			if edge.Data.Logic == logic {
				checkEdge = edge
				break
			}
		}
		var target model.Target
		err = global.GVA_DB.First(&target, "edge_id = ?", checkEdge.ID).Error
		if err != nil {
			return
		}
		var n model.NextFlow
		n.EdgeID = checkEdge.ID
		n.NodeID = target.Cell

		var edge model.Edge
		err = global.GVA_DB.First(&edge, "id = ?", checkEdge.ID).Error
		if err != nil {
			return
		}
		n.Edge = edge
		var node model.Node
		err = global.GVA_DB.First(&node, "id = ?", target.Cell).Error
		if err != nil {
			return
		}
		n.Node = node
		next = append(next, n)
	default:
		// 普通节点对source判断 如果多于一个返回普通节点不能有多个出口
		if len(source) > 1 || len(source) == 0 {
			err = errors.New("普通节点出口数量有误")
			return
		}

		var target model.Target
		err = global.GVA_DB.First(&target, "edge_id = ?", source[0].EdgeID).Error
		if err != nil {
			return
		}

		var n model.NextFlow
		n.EdgeID = source[0].EdgeID
		n.NodeID = target.Cell

		var edge model.Edge
		err = global.GVA_DB.First(&edge, "id = ?", source[0].EdgeID).Error
		if err != nil {
			return
		}
		n.Edge = edge
		var node model.Node
		err = global.GVA_DB.First(&node, "id = ?", target.Cell).Error
		if err != nil {
			return
		}
		n.Node = node
		next = append(next, n)
	}

	//下一个节点

	for i := range next {
		var targetNode model.Node
		err = global.GVA_DB.First(&targetNode, "id = ?", next[i].NodeID).Error
		switch targetNode.Shape {
		case model.EVENT_NODE, model.MERGE_NODE, model.END_NODE, model.END_SUCCESS_NODE, model.END_FAIL_NODE, model.START_NODE:
			// 事件 开始 结束 合并 四个节点都是直接返回当前节点
			return

		case model.DECISION_NODE, model.PARALLEL_NODE:
			// 返回当前节点和下面的多个节点
			n, err := flowService.Next(next[i].NodeID, logic)
			if err != nil {
				return nil, err
			}
			next[i].Next = append(next[i].Next, n...)
			return next, nil
		case model.HTTP_NODE, model.SCRIPT_NODE:
			// 自动执行节点继续向下探测
			n, err := flowService.Next(next[i].NodeID, logic)
			if err != nil {
				return nil, err
			}
			next[i].Next = append(next[i].Next, n...)
			return next, nil
			// 检查上方节点是否已经完全完成，如果完全完成则返回当前节点（login的拼接）和下一节点
		}
	}
	return
}
