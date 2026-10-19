package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/flow/model"
	flowReq "github.com/koomx/feking/server/plugin/flow/model/request"
	"github.com/gofrs/uuid/v5"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type runtimeEdge struct {
	ID         string
	SourceID   string
	TargetID   string
	Logic      string
	Expression string
}

type runtimeGraph struct {
	Nodes       map[string]model.Node
	Outgoing    map[string][]runtimeEdge
	Incoming    map[string][]runtimeEdge
	StartNodeID string
}

// 开始流程
func (flowService *FlowService) StartTransitionExample(req flowReq.StartTransitionExample, operation uint) (workUUID uuid.UUID, err error) {
	if req.FlowUUID == uuid.Nil {
		return uuid.Nil, errors.New("flowUUID不能为空")
	}
	if req.WorkType == "" {
		req.WorkType = "flow"
	}
	workUUID, _ = uuid.NewV4()
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		graph, gErr := flowService.loadRuntimeGraph(tx, req.FlowUUID)
		if gErr != nil {
			return gErr
		}
		startNode, ok := graph.Nodes[graph.StartNodeID]
		if !ok {
			return errors.New("流程缺少开始节点")
		}

		work := model.TransitionExample{
			FlowUUID:       req.FlowUUID,
			WorkUUID:       workUUID,
			WorkType:       req.WorkType,
			Operator:       operation,
			Starter:        operation,
			Status:         model.WorkStatusRunning,
			Round:          1,
			NodeOperators:  normalizeJSON(req.NodeOperators, "{}"),
			CurrentNodeIDs: normalizeJSON(nil, "[]"),
			Attr:           normalizeJSON(req.Attr, "{}"),
		}
		if cErr := tx.Create(&work).Error; cErr != nil {
			return cErr
		}

		startStep := flowService.newStepByNode(work, startNode, 0)
		startStep.Status = model.StepStatusDone
		startStep.Action = model.StepActionStart
		startStep.Comment = "流程发起"
		startStep.Operator = operation
		startStep.Assignee = uintSliceJSON([]uint{operation})
		startStep.Attr = normalizeJSON(req.Attr, "{}")
		if cErr := tx.Create(&startStep).Error; cErr != nil {
			return cErr
		}

		nodeOperators := parseNodeOperators(work.NodeOperators)
		if dErr := flowService.dispatchFromNode(tx, graph, &work, nodeOperators, startNode.ID, "", startStep.ID, operation, startStep.Attr, 0); dErr != nil {
			return dErr
		}
		return flowService.refreshWorkState(tx, &work)
	})
	return workUUID, err
}

// GetTransitionExample 根据ID获取流转详情
func (flowService *FlowService) GetTransitionExampleStep(UUID string) (step []model.TransitionExampleStep, err error) {
	err = global.GVA_DB.Where("work_uuid = ?", UUID).Order("id asc").Find(&step).Error
	return
}

// GetTransitionExampleInfoList 分页获取流转示例记录
func (flowService *FlowService) GetTransitionExampleInfoList(info flowReq.TransitionExampleSearch) (list []model.TransitionExample, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&model.TransitionExample{})
	var transitionExamples []model.TransitionExample
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Order("id desc").Find(&transitionExamples).Error
	return transitionExamples, total, err
}

// TransitionExampleNext 办理下一步
func (flowService *FlowService) TransitionExampleNext(tx *gorm.DB, req flowReq.TransitionExampleNext, operator uint) (err error) {
	if tx == nil {
		return global.GVA_DB.Transaction(func(innerTx *gorm.DB) error {
			return flowService.transitionExampleNext(innerTx, req, operator)
		})
	}
	return flowService.transitionExampleNext(tx, req, operator)
}

func (flowService *FlowService) transitionExampleNext(tx *gorm.DB, req flowReq.TransitionExampleNext, operator uint) error {
	if req.WorkUUID == uuid.Nil {
		return errors.New("workUUID不能为空")
	}

	var work model.TransitionExample
	if err := tx.Where("work_uuid = ?", req.WorkUUID).First(&work).Error; err != nil {
		return err
	}
	if work.Status == model.WorkStatusCompleted || work.Status == model.WorkStatusCanceled {
		return fmt.Errorf("当前流程状态[%s]不允许继续流转", work.Status)
	}

	activeStep, err := flowService.resolveActiveStep(tx, work, req.StepID, req.NodeID)
	if err != nil {
		return err
	}
	if err = flowService.ensureOperatorAllowed(activeStep, operator); err != nil {
		return err
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	switch action {
	case "", model.StepActionApprove, model.StepActionSubmit:
		action = model.StepActionApprove
	case model.StepActionReject:
		// reject
	default:
		return fmt.Errorf("不支持的动作[%s]", action)
	}

	activeStep.Operator = operator
	mergedAttr := mergeAttr(activeStep.Attr, req.Attr)
	activeStep.Attr = mergedAttr
	activeStep.Logic = strings.TrimSpace(req.Logic)
	activeStep.Action = action
	activeStep.Comment = strings.TrimSpace(req.Comment)
	if action == model.StepActionReject {
		activeStep.Status = model.StepStatusRejected
	} else {
		activeStep.Status = model.StepStatusDone
	}
	if err = tx.Save(&activeStep).Error; err != nil {
		return err
	}

	work.Operator = operator
	work.Attr = mergedAttr

	if action != model.StepActionReject || strings.TrimSpace(req.Logic) != "" {
		graph, gErr := flowService.loadRuntimeGraph(tx, work.FlowUUID)
		if gErr != nil {
			return gErr
		}
		nodeOperators := parseNodeOperators(work.NodeOperators)
		if dErr := flowService.dispatchFromNode(tx, graph, &work, nodeOperators, activeStep.NodeID, activeStep.Logic, activeStep.ID, operator, activeStep.Attr, 0); dErr != nil {
			return dErr
		}
	} else {
		work.Status = model.WorkStatusRejected
	}

	return flowService.refreshWorkState(tx, &work)
}

// TransitionExampleRollback 节点回退
func (flowService *FlowService) TransitionExampleRollback(tx *gorm.DB, req flowReq.TransitionExampleRollback, operator uint) (err error) {
	if tx == nil {
		return global.GVA_DB.Transaction(func(innerTx *gorm.DB) error {
			return flowService.transitionExampleRollback(innerTx, req, operator)
		})
	}
	return flowService.transitionExampleRollback(tx, req, operator)
}

func (flowService *FlowService) transitionExampleRollback(tx *gorm.DB, req flowReq.TransitionExampleRollback, operator uint) error {
	if req.WorkUUID == uuid.Nil {
		return errors.New("workUUID不能为空")
	}
	var work model.TransitionExample
	if err := tx.Where("work_uuid = ?", req.WorkUUID).First(&work).Error; err != nil {
		return err
	}

	activeStep, err := flowService.resolveActiveStep(tx, work, req.StepID, "")
	if err != nil {
		return err
	}
	if !activeStep.AllowRollback {
		return errors.New("当前节点不允许回退")
	}
	if err = flowService.ensureOperatorAllowed(activeStep, operator); err != nil {
		return err
	}

	targetStep, err := flowService.resolveRollbackTargetStep(tx, work, req.TargetStepID, activeStep.ID)
	if err != nil {
		return err
	}

	graph, gErr := flowService.loadRuntimeGraph(tx, work.FlowUUID)
	if gErr != nil {
		return gErr
	}
	targetNode, ok := graph.Nodes[targetStep.NodeID]
	if !ok {
		return fmt.Errorf("目标节点[%s]不存在", targetStep.NodeID)
	}
	if targetNode.Shape != model.EVENT_NODE {
		return errors.New("仅支持回退到业务节点(event-node)")
	}

	updateData := map[string]interface{}{
		"status":   model.StepStatusRolledBack,
		"action":   model.StepActionRollback,
		"operator": operator,
	}
	if strings.TrimSpace(req.Reason) != "" {
		updateData["comment"] = strings.TrimSpace(req.Reason)
	}
	if err = tx.Model(&model.TransitionExampleStep{}).
		Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive).
		Updates(updateData).Error; err != nil {
		return err
	}

	work.Round++
	work.Status = model.WorkStatusRunning
	work.Operator = operator

	nodeOperators := parseNodeOperators(work.NodeOperators)
	assignee := flowService.resolveNodeAssignees(work, targetNode, nodeOperators)
	rollbackStep := flowService.newStepByNode(work, targetNode, activeStep.ID)
	rollbackStep.Status = model.StepStatusActive
	rollbackStep.Action = model.StepActionRollback
	rollbackStep.Comment = strings.TrimSpace(req.Reason)
	rollbackStep.Assignee = uintSliceJSON(assignee)
	rollbackStep.FormSchema = normalizeJSON(targetNode.Data.FormSchema, "{}")
	rollbackStep.Attr = normalizeJSON(targetStep.Attr, "{}")
	work.Attr = normalizeJSON(targetStep.Attr, "{}")
	if err = tx.Create(&rollbackStep).Error; err != nil {
		return err
	}

	return flowService.refreshWorkState(tx, &work)
}

func (flowService *FlowService) loadRuntimeGraph(tx *gorm.DB, flowUUID uuid.UUID) (*runtimeGraph, error) {
	if flowUUID == uuid.Nil {
		return nil, errors.New("flowUUID不能为空")
	}
	var graph model.Graph
	err := tx.Preload("Nodes").
		Preload("Nodes.Data").
		Preload("Edges").
		Preload("Edges.Data").
		Preload("Edges.Source").
		Preload("Edges.Target").
		First(&graph, "flow_uuid = ?", flowUUID.String()).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("流程图不存在，请先保存流程图")
		}
		return nil, err
	}

	rg := &runtimeGraph{
		Nodes:       map[string]model.Node{},
		Outgoing:    map[string][]runtimeEdge{},
		Incoming:    map[string][]runtimeEdge{},
		StartNodeID: "",
	}
	for _, node := range graph.Nodes {
		rg.Nodes[node.ID] = node
		if node.Shape == model.START_NODE {
			if rg.StartNodeID != "" {
				return nil, errors.New("流程图存在多个开始节点")
			}
			rg.StartNodeID = node.ID
		}
	}
	if rg.StartNodeID == "" {
		return nil, errors.New("流程图缺少开始节点")
	}

	for _, edge := range graph.Edges {
		if edge.Source == nil || edge.Target == nil {
			continue
		}
		re := runtimeEdge{
			ID:         edge.ID,
			SourceID:   edge.Source.Cell,
			TargetID:   edge.Target.Cell,
			Logic:      strings.TrimSpace(edge.Data.Logic),
			Expression: strings.TrimSpace(edge.Data.Expression),
		}
		rg.Outgoing[re.SourceID] = append(rg.Outgoing[re.SourceID], re)
		rg.Incoming[re.TargetID] = append(rg.Incoming[re.TargetID], re)
	}

	for nodeID := range rg.Outgoing {
		sort.Slice(rg.Outgoing[nodeID], func(i, j int) bool {
			return rg.Outgoing[nodeID][i].ID < rg.Outgoing[nodeID][j].ID
		})
	}
	for nodeID := range rg.Incoming {
		sort.Slice(rg.Incoming[nodeID], func(i, j int) bool {
			return rg.Incoming[nodeID][i].ID < rg.Incoming[nodeID][j].ID
		})
	}

	return rg, nil
}

func (flowService *FlowService) dispatchFromNode(tx *gorm.DB, graph *runtimeGraph, work *model.TransitionExample, nodeOperators map[string][]uint, fromNodeID, logic string, fromStepID uint, operator uint, attr datatypes.JSON, depth int) error {
	if depth > 64 {
		return errors.New("流程图自动节点深度超过限制，请检查是否存在循环")
	}
	fromNode, ok := graph.Nodes[fromNodeID]
	if !ok {
		return fmt.Errorf("节点[%s]不存在", fromNodeID)
	}
	edges, err := flowService.selectNextEdges(fromNode, graph.Outgoing[fromNodeID], logic, attr)
	if err != nil {
		return err
	}
	for _, edge := range edges {
		nextLogic := logic
		if fromNode.Shape == model.DECISION_NODE {
			nextLogic = strings.TrimSpace(edge.Logic)
		}
		if err = flowService.activateNode(tx, graph, work, nodeOperators, edge.TargetID, nextLogic, fromStepID, operator, attr, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (flowService *FlowService) activateNode(tx *gorm.DB, graph *runtimeGraph, work *model.TransitionExample, nodeOperators map[string][]uint, nodeID, logic string, fromStepID uint, operator uint, attr datatypes.JSON, depth int) error {
	if depth > 64 {
		return errors.New("流程图自动节点深度超过限制，请检查是否存在循环")
	}
	node, ok := graph.Nodes[nodeID]
	if !ok {
		return fmt.Errorf("节点[%s]不存在", nodeID)
	}

	switch node.Shape {
	case model.EVENT_NODE:
		assignee := flowService.resolveNodeAssignees(*work, node, nodeOperators)
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusActive
		step.Action = model.StepActionSystem
		step.Assignee = uintSliceJSON(assignee)
		step.Attr = normalizeJSON(attr, "{}")
		work.Attr = normalizeJSON(attr, "{}")
		return tx.Create(&step).Error
	case model.HTTP_NODE:
		nextAttr, stepAttr, execErr := flowService.executeHTTPNode(node, attr)
		if execErr != nil {
			return execErr
		}
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(stepAttr, "{}")
		step.Assignee = uintSliceJSON(nil)
		if err := tx.Create(&step).Error; err != nil {
			return err
		}
		work.Attr = normalizeJSON(nextAttr, "{}")
		return flowService.dispatchFromNode(tx, graph, work, nodeOperators, node.ID, logic, step.ID, operator, nextAttr, depth+1)
	case model.SCRIPT_NODE:
		nextAttr, stepAttr, execErr := flowService.executeScriptNode(node, attr)
		if execErr != nil {
			return execErr
		}
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(stepAttr, "{}")
		step.Assignee = uintSliceJSON(nil)
		if err := tx.Create(&step).Error; err != nil {
			return err
		}
		work.Attr = normalizeJSON(nextAttr, "{}")
		return flowService.dispatchFromNode(tx, graph, work, nodeOperators, node.ID, logic, step.ID, operator, nextAttr, depth+1)
	case model.MERGE_NODE:
		ready, mergedLogic, mergeStep, err := flowService.tryCompleteMergeNode(tx, graph, work, node, fromStepID, operator, attr)
		if err != nil {
			return err
		}
		if !ready {
			return nil
		}
		work.Attr = normalizeJSON(attr, "{}")
		return flowService.dispatchFromNode(tx, graph, work, nodeOperators, node.ID, mergedLogic, mergeStep.ID, operator, attr, depth+1)
	case model.END_NODE, model.END_SUCCESS_NODE, model.END_FAIL_NODE:
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(attr, "{}")
		step.Assignee = uintSliceJSON(nil)
		work.Attr = normalizeJSON(attr, "{}")
		return tx.Create(&step).Error
	default:
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(attr, "{}")
		step.Assignee = uintSliceJSON(nil)
		if err := tx.Create(&step).Error; err != nil {
			return err
		}
		work.Attr = normalizeJSON(attr, "{}")
		return flowService.dispatchFromNode(tx, graph, work, nodeOperators, node.ID, logic, step.ID, operator, attr, depth+1)
	}
}

func (flowService *FlowService) tryCompleteMergeNode(tx *gorm.DB, graph *runtimeGraph, work *model.TransitionExample, mergeNode model.Node, fromStepID uint, operator uint, attr datatypes.JSON) (bool, string, *model.TransitionExampleStep, error) {
	var mergeDoneCount int64
	err := tx.Model(&model.TransitionExampleStep{}).
		Where("work_uuid = ? AND round = ? AND node_id = ? AND status = ?", work.WorkUUID, work.Round, mergeNode.ID, model.StepStatusDone).
		Count(&mergeDoneCount).Error
	if err != nil {
		return false, "", nil, err
	}
	if mergeDoneCount > 0 {
		return false, "", nil, nil
	}

	incoming := graph.Incoming[mergeNode.ID]
	if len(incoming) == 0 {
		step := flowService.newStepByNode(*work, mergeNode, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Attr = normalizeJSON(attr, "{}")
		if cErr := tx.Create(&step).Error; cErr != nil {
			return false, "", nil, cErr
		}
		return true, "", &step, nil
	}

	sourceSet := map[string]struct{}{}
	for _, edge := range incoming {
		sourceSet[edge.SourceID] = struct{}{}
	}
	sourceIDs := make([]string, 0, len(sourceSet))
	for nodeID := range sourceSet {
		sourceIDs = append(sourceIDs, nodeID)
	}
	sort.Strings(sourceIDs)

	var activeCount int64
	err = tx.Model(&model.TransitionExampleStep{}).
		Where("work_uuid = ? AND round = ? AND node_id IN ? AND status = ?", work.WorkUUID, work.Round, sourceIDs, model.StepStatusActive).
		Count(&activeCount).Error
	if err != nil {
		return false, "", nil, err
	}
	if activeCount > 0 {
		return false, "", nil, nil
	}

	var doneSteps []model.TransitionExampleStep
	err = tx.Where("work_uuid = ? AND round = ? AND node_id IN ? AND status IN ?", work.WorkUUID, work.Round, sourceIDs, []string{model.StepStatusDone, model.StepStatusRejected, model.StepStatusSkipped}).
		Order("id asc").
		Find(&doneSteps).Error
	if err != nil {
		return false, "", nil, err
	}
	latestDone := map[string]model.TransitionExampleStep{}
	for _, s := range doneSteps {
		if v, ok := latestDone[s.NodeID]; !ok || s.ID > v.ID {
			latestDone[s.NodeID] = s
		}
	}
	if len(latestDone) < len(sourceIDs) {
		return false, "", nil, nil
	}

	logicList := make([]string, 0, len(sourceIDs))
	for _, sourceID := range sourceIDs {
		if l := strings.TrimSpace(latestDone[sourceID].Logic); l != "" {
			logicList = append(logicList, l)
		}
	}
	mergedLogic := strings.Join(logicList, ",")

	step := flowService.newStepByNode(*work, mergeNode, fromStepID)
	step.Status = model.StepStatusDone
	step.Action = model.StepActionSystem
	step.Operator = operator
	step.Logic = mergedLogic
	step.Attr = normalizeJSON(attr, "{}")
	if cErr := tx.Create(&step).Error; cErr != nil {
		return false, "", nil, cErr
	}
	return true, mergedLogic, &step, nil
}

func (flowService *FlowService) selectNextEdges(node model.Node, edges []runtimeEdge, logic string, attr datatypes.JSON) ([]runtimeEdge, error) {
	switch node.Shape {
	case model.PARALLEL_NODE:
		if len(edges) == 0 {
			return nil, nil
		}
		return edges, nil
	case model.DECISION_NODE:
		if len(edges) == 0 {
			return nil, nil
		}
		logic = strings.TrimSpace(logic)
		if logic != "" {
			for _, edge := range edges {
				if strings.TrimSpace(edge.Logic) == logic {
					return []runtimeEdge{edge}, nil
				}
			}
			return nil, fmt.Errorf("决策节点[%s]未匹配到逻辑值[%s]", node.ID, logic)
		}

		var defaultEdges []runtimeEdge
		var matchedExpressionEdges []runtimeEdge
		for _, edge := range edges {
			expression := strings.TrimSpace(edge.Expression)
			if expression != "" {
				matched, evalErr := evaluateConditionExpression(expression, attr)
				if evalErr != nil {
					return nil, fmt.Errorf("决策节点[%s]条件表达式[%s]执行失败: %w", node.ID, expression, evalErr)
				}
				if matched {
					matchedExpressionEdges = append(matchedExpressionEdges, edge)
				}
				continue
			}
			if strings.TrimSpace(edge.Logic) == "" {
				defaultEdges = append(defaultEdges, edge)
			}
		}

		if len(matchedExpressionEdges) == 1 {
			return matchedExpressionEdges, nil
		}
		if len(matchedExpressionEdges) > 1 {
			return nil, fmt.Errorf("决策节点[%s]命中多个条件表达式分支，请保证表达式互斥", node.ID)
		}
		if len(defaultEdges) == 1 {
			return defaultEdges, nil
		}
		if len(defaultEdges) > 1 {
			return nil, fmt.Errorf("决策节点[%s]存在多个默认分支", node.ID)
		}
		if len(edges) == 1 {
			return edges, nil
		}
		return nil, fmt.Errorf("决策节点[%s]未命中分支，请传入logic或配置默认分支", node.ID)
	default:
		if len(edges) == 0 {
			return nil, nil
		}
		if len(edges) > 1 {
			return nil, fmt.Errorf("节点[%s]存在多个出口，请使用并行节点或决策节点", node.ID)
		}
		return []runtimeEdge{edges[0]}, nil
	}
}

func (flowService *FlowService) resolveActiveStep(tx *gorm.DB, work model.TransitionExample, stepID uint, nodeID string) (model.TransitionExampleStep, error) {
	var step model.TransitionExampleStep
	if stepID != 0 {
		err := tx.Where("id = ? AND work_uuid = ?", stepID, work.WorkUUID).First(&step).Error
		if err != nil {
			return step, err
		}
		if step.Round != work.Round {
			return step, errors.New("当前步骤不在实例当前轮次")
		}
		if step.Status != model.StepStatusActive {
			return step, errors.New("当前步骤不是活动状态")
		}
		if nodeID != "" && nodeID != step.NodeID {
			return step, errors.New("节点ID与步骤不匹配")
		}
		return step, nil
	}

	query := tx.Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive)
	if nodeID != "" {
		query = query.Where("node_id = ?", nodeID)
	}
	var activeSteps []model.TransitionExampleStep
	if err := query.Order("id asc").Find(&activeSteps).Error; err != nil {
		return step, err
	}
	if len(activeSteps) == 0 {
		return step, errors.New("没有可办理的活动节点")
	}
	if len(activeSteps) > 1 {
		return step, errors.New("存在多个活动节点，请传入stepID")
	}
	return activeSteps[0], nil
}

func (flowService *FlowService) resolveRollbackTargetStep(tx *gorm.DB, work model.TransitionExample, targetStepID uint, currentStepID uint) (model.TransitionExampleStep, error) {
	var target model.TransitionExampleStep
	if targetStepID != 0 {
		err := tx.Where("id = ? AND work_uuid = ?", targetStepID, work.WorkUUID).First(&target).Error
		if err != nil {
			return target, err
		}
		if target.ID == currentStepID {
			return target, errors.New("不能回退到当前节点")
		}
		if target.Status == model.StepStatusActive {
			return target, errors.New("目标步骤仍处于活动状态")
		}
		return target, nil
	}

	err := tx.Where("work_uuid = ? AND id < ? AND node_shape = ? AND status IN ?", work.WorkUUID, currentStepID, model.EVENT_NODE, []string{model.StepStatusDone, model.StepStatusRejected}).
		Order("id desc").
		First(&target).Error
	if err == nil {
		return target, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return target, err
	}

	err = tx.Where("work_uuid = ? AND id < ? AND status IN ?", work.WorkUUID, currentStepID, []string{model.StepStatusDone, model.StepStatusRejected}).
		Order("id desc").
		First(&target).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return target, errors.New("没有可回退的历史步骤")
		}
		return target, err
	}
	return target, nil
}

func (flowService *FlowService) refreshWorkState(tx *gorm.DB, work *model.TransitionExample) error {
	var activeSteps []model.TransitionExampleStep
	err := tx.Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive).
		Order("id asc").
		Find(&activeSteps).Error
	if err != nil {
		return err
	}

	activeNodeSet := map[string]struct{}{}
	for _, step := range activeSteps {
		activeNodeSet[step.NodeID] = struct{}{}
	}
	activeNodeIDs := make([]string, 0, len(activeNodeSet))
	for nodeID := range activeNodeSet {
		activeNodeIDs = append(activeNodeIDs, nodeID)
	}
	sort.Strings(activeNodeIDs)
	work.CurrentNodeIDs = mustJSON(activeNodeIDs)

	if len(activeNodeIDs) > 0 {
		work.Status = model.WorkStatusRunning
	} else if work.Status == model.WorkStatusRunning {
		var failEndCount int64
		err = tx.Model(&model.TransitionExampleStep{}).
			Where("work_uuid = ? AND round = ? AND node_shape = ? AND status = ?", work.WorkUUID, work.Round, model.END_FAIL_NODE, model.StepStatusDone).
			Count(&failEndCount).Error
		if err != nil {
			return err
		}
		if failEndCount > 0 {
			work.Status = model.WorkStatusRejected
		} else {
			var successEndCount int64
			err = tx.Model(&model.TransitionExampleStep{}).
				Where("work_uuid = ? AND round = ? AND node_shape IN ? AND status = ?", work.WorkUUID, work.Round, []string{model.END_NODE, model.END_SUCCESS_NODE}, model.StepStatusDone).
				Count(&successEndCount).Error
			if err != nil {
				return err
			}
			if successEndCount > 0 {
				work.Status = model.WorkStatusCompleted
			}
		}
	}

	if work.Status == model.WorkStatusRunning {
		var rejectedCount int64
		err = tx.Model(&model.TransitionExampleStep{}).
			Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusRejected).
			Count(&rejectedCount).Error
		if err != nil {
			return err
		}
		if rejectedCount > 0 && len(activeNodeIDs) == 0 {
			work.Status = model.WorkStatusRejected
		}
	}

	return tx.Save(work).Error
}

func (flowService *FlowService) newStepByNode(work model.TransitionExample, node model.Node, fromStepID uint) model.TransitionExampleStep {
	title := strings.TrimSpace(node.Data.Title)
	if title == "" {
		title = node.Shape
	}
	return model.TransitionExampleStep{
		FlowUUID:      work.FlowUUID,
		WorkUUID:      work.WorkUUID,
		WorkType:      work.WorkType,
		NodeID:        node.ID,
		NodeTitle:     title,
		NodeShape:     node.Shape,
		FromStepID:    fromStepID,
		Round:         work.Round,
		Assignee:      uintSliceJSON(nil),
		AllowRollback: node.Data.AllowRollback,
		FormSchema:    normalizeJSON(node.Data.FormSchema, "{}"),
		Attr:          normalizeJSON(nil, "{}"),
	}
}

func (flowService *FlowService) resolveNodeAssignees(work model.TransitionExample, node model.Node, nodeOperators map[string][]uint) []uint {
	startAssignIDs := []uint{}
	if ids, ok := nodeOperators[node.ID]; ok && len(ids) > 0 {
		startAssignIDs = uniqueUint(ids)
	}
	configuredIDs := parseUintSlice(node.Data.Assignee)
	mode := strings.ToLower(strings.TrimSpace(node.Data.AssigneeMode))
	switch mode {
	case "initiator":
		if work.Starter != 0 {
			return []uint{work.Starter}
		}
		if len(configuredIDs) > 0 {
			return configuredIDs
		}
		if len(startAssignIDs) > 0 {
			return startAssignIDs
		}
	case "start", "runtime":
		if len(startAssignIDs) > 0 {
			return startAssignIDs
		}
		if len(configuredIDs) > 0 {
			return configuredIDs
		}
	default:
		// fixed/unknown: 保持兼容，允许发起时参数覆盖
		if len(startAssignIDs) > 0 {
			return startAssignIDs
		}
		if len(configuredIDs) > 0 {
			return configuredIDs
		}
	}
	if work.Starter != 0 {
		return []uint{work.Starter}
	}
	return nil
}

func (flowService *FlowService) ensureOperatorAllowed(step model.TransitionExampleStep, operator uint) error {
	assignee := parseUintSlice(step.Assignee)
	if len(assignee) == 0 {
		return nil
	}
	for _, userID := range assignee {
		if userID == operator {
			return nil
		}
	}
	return fmt.Errorf("当前节点指定办理人不包含用户ID=%d", operator)
}

func normalizeJSON(raw datatypes.JSON, fallback string) datatypes.JSON {
	if len(raw) == 0 {
		return datatypes.JSON([]byte(fallback))
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || !json.Valid([]byte(trimmed)) {
		return datatypes.JSON([]byte(fallback))
	}
	return datatypes.JSON([]byte(trimmed))
}

func mergeAttr(base datatypes.JSON, patch datatypes.JSON) datatypes.JSON {
	baseMap := jsonToMap(base)
	patchMap := jsonToMap(patch)
	return mustJSON(mergeMapRecursive(baseMap, patchMap))
}

func mergeMapRecursive(base map[string]interface{}, patch map[string]interface{}) map[string]interface{} {
	if base == nil {
		base = map[string]interface{}{}
	}
	for key, value := range patch {
		patchMap, patchIsMap := value.(map[string]interface{})
		baseMap, baseIsMap := base[key].(map[string]interface{})
		if patchIsMap {
			if !baseIsMap {
				baseMap = map[string]interface{}{}
			}
			base[key] = mergeMapRecursive(baseMap, patchMap)
			continue
		}
		base[key] = value
	}
	return base
}

func mustJSON(v interface{}) datatypes.JSON {
	b, _ := json.Marshal(v)
	return datatypes.JSON(b)
}

func parseNodeOperators(raw datatypes.JSON) map[string][]uint {
	result := map[string][]uint{}
	if len(raw) == 0 {
		return result
	}

	var direct map[string][]uint
	if err := json.Unmarshal(raw, &direct); err == nil {
		for nodeID, ids := range direct {
			result[nodeID] = uniqueUint(ids)
		}
		return result
	}

	var generic map[string]interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		return result
	}
	for nodeID, v := range generic {
		switch vv := v.(type) {
		case []interface{}:
			result[nodeID] = uniqueUint(interfaceSliceToUint(vv))
		default:
			if id, ok := anyToUint(vv); ok {
				result[nodeID] = []uint{id}
			}
		}
	}
	return result
}

func parseUintSlice(raw datatypes.JSON) []uint {
	if len(raw) == 0 {
		return nil
	}
	var direct []uint
	if err := json.Unmarshal(raw, &direct); err == nil {
		return uniqueUint(direct)
	}

	var strDirect []string
	if err := json.Unmarshal(raw, &strDirect); err == nil {
		ids := make([]uint, 0, len(strDirect))
		for _, s := range strDirect {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			u, convErr := strconv.ParseUint(s, 10, 64)
			if convErr == nil {
				ids = append(ids, uint(u))
			}
		}
		return uniqueUint(ids)
	}

	var generic []interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil
	}
	return uniqueUint(interfaceSliceToUint(generic))
}

func interfaceSliceToUint(values []interface{}) []uint {
	ids := make([]uint, 0, len(values))
	for _, value := range values {
		if id, ok := anyToUint(value); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func anyToUint(value interface{}) (uint, bool) {
	switch v := value.(type) {
	case float64:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case float32:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int64:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case uint:
		return v, true
	case uint64:
		return uint(v), true
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return 0, false
		}
		u, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return uint(u), true
	default:
		return 0, false
	}
}

func uniqueUint(ids []uint) []uint {
	if len(ids) == 0 {
		return []uint{}
	}
	set := map[uint]struct{}{}
	for _, id := range ids {
		if id == 0 {
			continue
		}
		set[id] = struct{}{}
	}
	result := make([]uint, 0, len(set))
	for id := range set {
		result = append(result, id)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i] < result[j]
	})
	return result
}

func uintSliceJSON(ids []uint) datatypes.JSON {
	return mustJSON(uniqueUint(ids))
}
