package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"
)

// AIDecisionFunc AI决策函数类型
type AIDecisionFunc func(ctx *ExecutionContext, inputs map[string]interface{}) (NodeStatus, map[string]interface{})

// AIConditionFunc AI条件函数类型
type AIConditionFunc func(ctx *ExecutionContext, inputs map[string]interface{}) (bool, map[string]interface{})

// WeightedOption 带权重的选项
type WeightedOption struct {
	Node   Node
	Weight float64
	Name   string
}

// AIDecisionNode AI决策节点 - 基于上下文进行智能决策
type AIDecisionNode struct {
	*BaseNode
	decisionFunc AIDecisionFunc
	inputs       map[string]interface{}
	outputs      map[string]interface{}
	confidence   float64
}

// NewAIDecisionNode 创建AI决策节点
func NewAIDecisionNode(name string, decisionFunc AIDecisionFunc) *AIDecisionNode {
	return &AIDecisionNode{
		BaseNode:     NewBaseNode(name, AINode),
		decisionFunc: decisionFunc,
		inputs:       make(map[string]interface{}),
		outputs:      make(map[string]interface{}),
		confidence:   0.0,
	}
}

// Execute 执行AI决策节点
func (ai *AIDecisionNode) Execute(ctx *ExecutionContext) NodeStatus {
	if ai.decisionFunc == nil {
		ai.Status = Failure
		return ai.Status
	}

	// 从黑板和上下文收集输入数据
	ai.collectInputs(ctx)

	// 执行AI决策
	status, outputs := ai.decisionFunc(ctx, ai.inputs)
	ai.outputs = outputs
	ai.Status = status

	// 将输出写入黑板
	ai.writeOutputs(ctx)

	return ai.Status
}

// collectInputs 收集输入数据
func (ai *AIDecisionNode) collectInputs(ctx *ExecutionContext) {
	// 从黑板收集数据
	ai.inputs["blackboard"] = ai.exportBlackBoardData(ctx.BlackBoard)
	ai.inputs["elapsed_time"] = time.Since(ctx.StartTime).Seconds()
	ai.inputs["node_name"] = ai.Name
	ai.inputs["node_id"] = ai.ID

	// 从用户数据收集
	ai.inputs["user_data"] = ctx.UserData
}

// writeOutputs 写入输出数据
func (ai *AIDecisionNode) writeOutputs(ctx *ExecutionContext) {
	if confidence, exists := ai.outputs["confidence"]; exists {
		if conf, ok := confidence.(float64); ok {
			ai.confidence = conf
		}
	}

	// 将AI决策的结果写入黑板
	for key, value := range ai.outputs {
		if key != "confidence" { // 置信度不写入黑板
			ctx.BlackBoard.Set("ai_"+key, value)
		}
	}
}

// exportBlackBoardData 导出黑板数据
func (ai *AIDecisionNode) exportBlackBoardData(bb *BlackBoard) map[string]interface{} {
	// 这里简化处理，实际实现中可能需要更复杂的序列化逻辑
	return bb.data
}

// GetConfidence 获取决策置信度
func (ai *AIDecisionNode) GetConfidence() float64 {
	return ai.confidence
}

// Clone 克隆节点
func (ai *AIDecisionNode) Clone() Node {
	return NewAIDecisionNode(ai.Name, ai.decisionFunc)
}

// AIWeightedSelectorNode AI权重选择器节点 - 基于AI评估选择最合适的子节点
type AIWeightedSelectorNode struct {
	*BaseNode
	evaluationFunc func(ctx *ExecutionContext, node Node) float64
	options        []WeightedOption
	selectedOption *WeightedOption
}

// NewAIWeightedSelectorNode 创建AI权重选择器节点
func NewAIWeightedSelectorNode(name string, evaluationFunc func(ctx *ExecutionContext, node Node) float64) *AIWeightedSelectorNode {
	return &AIWeightedSelectorNode{
		BaseNode:       NewBaseNode(name, AINode),
		evaluationFunc: evaluationFunc,
		options:        make([]WeightedOption, 0),
	}
}

// AddWeightedOption 添加带权重的选项
func (aws *AIWeightedSelectorNode) AddWeightedOption(node Node, weight float64, optionName string) {
	option := WeightedOption{
		Node:   node,
		Weight: weight,
		Name:   optionName,
	}
	aws.options = append(aws.options, option)
	aws.AddChild(node) // 同时添加为子节点
}

// Execute 执行AI权重选择器节点
func (aws *AIWeightedSelectorNode) Execute(ctx *ExecutionContext) NodeStatus {
	if len(aws.options) == 0 {
		aws.Status = Failure
		return aws.Status
	}

	// 如果还没有选择，进行AI评估
	if aws.selectedOption == nil {
		aws.selectedOption = aws.selectBestOption(ctx)
	}

	if aws.selectedOption == nil {
		aws.Status = Failure
		return aws.Status
	}

	// 执行选中的节点
	status := aws.selectedOption.Node.Execute(ctx)
	aws.Status = status

	// 如果执行完成，重置选择
	if status != Running {
		aws.selectedOption = nil
	}

	return aws.Status
}

// selectBestOption 选择最佳选项
func (aws *AIWeightedSelectorNode) selectBestOption(ctx *ExecutionContext) *WeightedOption {
	if aws.evaluationFunc == nil {
		// 如果没有评估函数，使用权重随机选择
		return aws.selectByWeight()
	}

	bestScore := -math.Inf(1)
	var bestOption *WeightedOption

	for i := range aws.options {
		option := &aws.options[i]
		// 结合AI评估和预设权重
		aiScore := aws.evaluationFunc(ctx, option.Node)
		finalScore := aiScore * option.Weight

		// 记录评估结果到黑板
		ctx.BlackBoard.Set(fmt.Sprintf("ai_eval_%s", option.Name), aiScore)
		ctx.BlackBoard.Set(fmt.Sprintf("ai_final_score_%s", option.Name), finalScore)

		if finalScore > bestScore {
			bestScore = finalScore
			bestOption = option
		}
	}

	// 记录最佳选择
	if bestOption != nil {
		ctx.BlackBoard.Set("ai_selected_option", bestOption.Name)
		ctx.BlackBoard.Set("ai_best_score", bestScore)
	}

	return bestOption
}

// selectByWeight 基于权重随机选择
func (aws *AIWeightedSelectorNode) selectByWeight() *WeightedOption {
	totalWeight := 0.0
	for _, option := range aws.options {
		totalWeight += option.Weight
	}

	if totalWeight <= 0 {
		return nil
	}

	random := rand.Float64() * totalWeight
	currentWeight := 0.0

	for i := range aws.options {
		option := &aws.options[i]
		currentWeight += option.Weight
		if random <= currentWeight {
			return option
		}
	}

	return nil
}

// Reset 重置节点
func (aws *AIWeightedSelectorNode) Reset() {
	aws.BaseNode.Reset()
	aws.selectedOption = nil
}

// Clone 克隆节点
func (aws *AIWeightedSelectorNode) Clone() Node {
	clone := NewAIWeightedSelectorNode(aws.Name, aws.evaluationFunc)
	for _, option := range aws.options {
		clone.AddWeightedOption(option.Node.Clone(), option.Weight, option.Name)
	}
	return clone
}

// AIPatternMatchNode AI模式匹配节点 - 基于模式匹配进行条件判断
type AIPatternMatchNode struct {
	*BaseNode
	patterns  []AIPattern
	matchFunc func(ctx *ExecutionContext, pattern AIPattern) float64
}

// AIPattern AI模式定义
type AIPattern struct {
	Name        string
	Description string
	Conditions  map[string]interface{}
	Weight      float64
	Action      func(ctx *ExecutionContext) NodeStatus
}

// NewAIPatternMatchNode 创建AI模式匹配节点
func NewAIPatternMatchNode(name string) *AIPatternMatchNode {
	return &AIPatternMatchNode{
		BaseNode:  NewBaseNode(name, AINode),
		patterns:  make([]AIPattern, 0),
		matchFunc: defaultPatternMatcher,
	}
}

// AddPattern 添加模式
func (apm *AIPatternMatchNode) AddPattern(pattern AIPattern) {
	apm.patterns = append(apm.patterns, pattern)
}

// SetMatchFunction 设置自定义匹配函数
func (apm *AIPatternMatchNode) SetMatchFunction(matchFunc func(ctx *ExecutionContext, pattern AIPattern) float64) {
	apm.matchFunc = matchFunc
}

// Execute 执行AI模式匹配节点
func (apm *AIPatternMatchNode) Execute(ctx *ExecutionContext) NodeStatus {
	if len(apm.patterns) == 0 {
		apm.Status = Failure
		return apm.Status
	}

	bestScore := -1.0
	var bestPattern *AIPattern

	// 评估所有模式
	for i := range apm.patterns {
		pattern := &apm.patterns[i]
		score := apm.matchFunc(ctx, *pattern)

		// 记录匹配分数
		ctx.BlackBoard.Set(fmt.Sprintf("pattern_score_%s", pattern.Name), score)

		if score > bestScore {
			bestScore = score
			bestPattern = pattern
		}
	}

	// 执行最匹配的模式
	if bestPattern != nil && bestScore > 0.5 { // 阈值可配置
		ctx.BlackBoard.Set("matched_pattern", bestPattern.Name)
		ctx.BlackBoard.Set("match_score", bestScore)

		if bestPattern.Action != nil {
			apm.Status = bestPattern.Action(ctx)
		} else {
			apm.Status = Success
		}
	} else {
		apm.Status = Failure
	}

	return apm.Status
}

// defaultPatternMatcher 默认模式匹配器
func defaultPatternMatcher(ctx *ExecutionContext, pattern AIPattern) float64 {
	score := 0.0
	totalConditions := len(pattern.Conditions)

	if totalConditions == 0 {
		return pattern.Weight
	}

	matchedConditions := 0
	for key, expectedValue := range pattern.Conditions {
		if value, exists := ctx.BlackBoard.Get(key); exists {
			if isValueMatch(value, expectedValue) {
				matchedConditions++
			}
		}
	}

	// 计算匹配度
	matchRatio := float64(matchedConditions) / float64(totalConditions)
	score = matchRatio * pattern.Weight

	return score
}

// isValueMatch 检查值是否匹配
func isValueMatch(actual, expected interface{}) bool {
	// 简单的值匹配逻辑
	if actual == expected {
		return true
	}

	// 处理字符串模式匹配
	if actualStr, ok := actual.(string); ok {
		if expectedStr, ok := expected.(string); ok {
			// 支持简单的通配符匹配
			if strings.Contains(expectedStr, "*") {
				pattern := strings.ReplaceAll(expectedStr, "*", "")
				return strings.Contains(actualStr, pattern)
			}
		}
	}

	return false
}

// Clone 克隆节点
func (apm *AIPatternMatchNode) Clone() Node {
	clone := NewAIPatternMatchNode(apm.Name)
	clone.patterns = make([]AIPattern, len(apm.patterns))
	copy(clone.patterns, apm.patterns)
	clone.matchFunc = apm.matchFunc
	return clone
}

// 预定义的AI决策函数

// CreateSimpleAIDecision 创建简单的AI决策函数
func CreateSimpleAIDecision(logic func(inputs map[string]interface{}) NodeStatus) AIDecisionFunc {
	return func(ctx *ExecutionContext, inputs map[string]interface{}) (NodeStatus, map[string]interface{}) {
		status := logic(inputs)
		outputs := map[string]interface{}{
			"decision":   status.String(),
			"confidence": 0.8,
			"timestamp":  time.Now(),
		}
		return status, outputs
	}
}

// CreateContextAwareDecision 创建上下文感知的AI决策函数
func CreateContextAwareDecision(logic func(*ExecutionContext, map[string]interface{}) (NodeStatus, float64)) AIDecisionFunc {
	return func(ctx *ExecutionContext, inputs map[string]interface{}) (NodeStatus, map[string]interface{}) {
		status, confidence := logic(ctx, inputs)
		outputs := map[string]interface{}{
			"decision":   status.String(),
			"confidence": confidence,
			"context_data": map[string]interface{}{
				"elapsed_time":    time.Since(ctx.StartTime).Seconds(),
				"blackboard_keys": len(ctx.BlackBoard.data),
			},
		}
		return status, outputs
	}
}

// CreateLearningDecision 创建学习型AI决策函数（简化版）
func CreateLearningDecision(historyKey string) AIDecisionFunc {
	return func(ctx *ExecutionContext, inputs map[string]interface{}) (NodeStatus, map[string]interface{}) {
		// 获取历史决策记录
		history := make([]map[string]interface{}, 0)
		if historyData, exists := ctx.BlackBoard.Get(historyKey); exists {
			if historySlice, ok := historyData.([]map[string]interface{}); ok {
				history = historySlice
			}
		}

		// 基于历史数据做决策（简化逻辑）
		status := Success
		confidence := 0.5

		if len(history) > 0 {
			// 分析历史成功率
			successCount := 0
			for _, record := range history {
				if record["status"] == "Success" {
					successCount++
				}
			}
			successRate := float64(successCount) / float64(len(history))

			if successRate > 0.7 {
				status = Success
				confidence = successRate
			} else if successRate < 0.3 {
				status = Failure
				confidence = 1.0 - successRate
			} else {
				// 中等成功率，可能需要更多信息
				status = Running
				confidence = 0.5
			}
		}

		// 记录当前决策
		currentRecord := map[string]interface{}{
			"status":     status.String(),
			"confidence": confidence,
			"timestamp":  time.Now(),
			"inputs":     inputs,
		}
		history = append(history, currentRecord)

		// 保持历史记录在合理范围内
		if len(history) > 100 {
			history = history[1:]
		}

		outputs := map[string]interface{}{
			"decision":     status.String(),
			"confidence":   confidence,
			"history_size": len(history),
			"success_rate": func() float64 {
				if len(history) == 0 {
					return 0.0
				}
				successCount := 0
				for _, record := range history {
					if record["status"] == "Success" {
						successCount++
					}
				}
				return float64(successCount) / float64(len(history))
			}(),
		}

		// 更新历史记录
		ctx.BlackBoard.Set(historyKey, history)

		return status, outputs
	}
}

// AI节点不能添加普通子节点的实现
func (ai *AIDecisionNode) AddChild(child Node) error {
	return fmt.Errorf("AI decision node cannot have children")
}

func (apm *AIPatternMatchNode) AddChild(child Node) error {
	return fmt.Errorf("AI pattern match node cannot have children")
}

// AI权重选择器可以添加子节点，但建议使用AddWeightedOption方法
