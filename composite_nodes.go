package main

import (
	"fmt"
	"sync"
)

// SequenceNode 顺序节点 - 依次执行所有子节点，直到有一个失败或全部成功
type SequenceNode struct {
	*BaseNode
	currentChildIndex int
}

// NewSequenceNode 创建顺序节点
func NewSequenceNode(name string) *SequenceNode {
	return &SequenceNode{
		BaseNode:          NewBaseNode(name, CompositeNode),
		currentChildIndex: 0,
	}
}

// Execute 执行顺序节点
func (s *SequenceNode) Execute(ctx *ExecutionContext) NodeStatus {
	// 如果没有子节点，返回成功
	if len(s.Children) == 0 {
		s.Status = Success
		return s.Status
	}

	// 从当前索引开始执行子节点
	for s.currentChildIndex < len(s.Children) {
		child := s.Children[s.currentChildIndex]
		status := child.Execute(ctx)

		switch status {
		case Success:
			s.currentChildIndex++
			continue
		case Failure:
			s.Status = Failure
			s.currentChildIndex = 0 // 重置索引
			return s.Status
		case Running:
			s.Status = Running
			return s.Status
		}
	}

	// 所有子节点都成功
	s.Status = Success
	s.currentChildIndex = 0 // 重置索引
	return s.Status
}

// Reset 重置顺序节点
func (s *SequenceNode) Reset() {
	s.BaseNode.Reset()
	s.currentChildIndex = 0
}

// Clone 克隆节点
func (s *SequenceNode) Clone() Node {
	clone := NewSequenceNode(s.Name)
	for _, child := range s.Children {
		clone.AddChild(child.Clone())
	}
	return clone
}

// SelectorNode 选择节点 - 依次执行子节点，直到有一个成功或全部失败
type SelectorNode struct {
	*BaseNode
	currentChildIndex int
}

// NewSelectorNode 创建选择节点
func NewSelectorNode(name string) *SelectorNode {
	return &SelectorNode{
		BaseNode:          NewBaseNode(name, CompositeNode),
		currentChildIndex: 0,
	}
}

// Execute 执行选择节点
func (sel *SelectorNode) Execute(ctx *ExecutionContext) NodeStatus {
	// 如果没有子节点，返回失败
	if len(sel.Children) == 0 {
		sel.Status = Failure
		return sel.Status
	}

	// 从当前索引开始执行子节点
	for sel.currentChildIndex < len(sel.Children) {
		child := sel.Children[sel.currentChildIndex]
		status := child.Execute(ctx)

		switch status {
		case Success:
			sel.Status = Success
			sel.currentChildIndex = 0 // 重置索引
			return sel.Status
		case Failure:
			sel.currentChildIndex++
			continue
		case Running:
			sel.Status = Running
			return sel.Status
		}
	}

	// 所有子节点都失败
	sel.Status = Failure
	sel.currentChildIndex = 0 // 重置索引
	return sel.Status
}

// Reset 重置选择节点
func (sel *SelectorNode) Reset() {
	sel.BaseNode.Reset()
	sel.currentChildIndex = 0
}

// Clone 克隆节点
func (sel *SelectorNode) Clone() Node {
	clone := NewSelectorNode(sel.Name)
	for _, child := range sel.Children {
		clone.AddChild(child.Clone())
	}
	return clone
}

// ParallelNode 并行节点 - 同时执行所有子节点
type ParallelNode struct {
	*BaseNode
	successThreshold int // 成功阈值
	failureThreshold int // 失败阈值
	childrenStatus   map[string]NodeStatus
	mutex            sync.RWMutex
}

// NewParallelNode 创建并行节点
func NewParallelNode(name string, successThreshold, failureThreshold int) *ParallelNode {
	return &ParallelNode{
		BaseNode:         NewBaseNode(name, CompositeNode),
		successThreshold: successThreshold,
		failureThreshold: failureThreshold,
		childrenStatus:   make(map[string]NodeStatus),
	}
}

// Execute 执行并行节点
func (p *ParallelNode) Execute(ctx *ExecutionContext) NodeStatus {
	if len(p.Children) == 0 {
		p.Status = Success
		return p.Status
	}

	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 初始化子节点状态
	if len(p.childrenStatus) == 0 {
		for _, child := range p.Children {
			p.childrenStatus[child.GetID()] = Invalid
		}
	}

	// 执行所有子节点
	var wg sync.WaitGroup
	statusChan := make(chan struct {
		id     string
		status NodeStatus
	}, len(p.Children))

	for _, child := range p.Children {
		// 如果子节点已经完成（成功或失败），跳过执行
		if status, exists := p.childrenStatus[child.GetID()]; exists &&
			(status == Success || status == Failure) {
			continue
		}

		wg.Add(1)
		go func(c Node) {
			defer wg.Done()
			status := c.Execute(ctx)
			statusChan <- struct {
				id     string
				status NodeStatus
			}{c.GetID(), status}
		}(child)
	}

	// 等待所有goroutine完成
	go func() {
		wg.Wait()
		close(statusChan)
	}()

	// 收集状态
	for result := range statusChan {
		p.childrenStatus[result.id] = result.status
	}

	// 统计成功和失败的数量
	successCount := 0
	failureCount := 0
	runningCount := 0

	for _, status := range p.childrenStatus {
		switch status {
		case Success:
			successCount++
		case Failure:
			failureCount++
		case Running:
			runningCount++
		}
	}

	// 判断整体状态
	if successCount >= p.successThreshold {
		p.Status = Success
		return p.Status
	}

	if failureCount >= p.failureThreshold {
		p.Status = Failure
		return p.Status
	}

	if runningCount > 0 {
		p.Status = Running
		return p.Status
	}

	// 默认为运行中
	p.Status = Running
	return p.Status
}

// Reset 重置并行节点
func (p *ParallelNode) Reset() {
	p.BaseNode.Reset()
	p.mutex.Lock()
	p.childrenStatus = make(map[string]NodeStatus)
	p.mutex.Unlock()
}

// Clone 克隆节点
func (p *ParallelNode) Clone() Node {
	clone := NewParallelNode(p.Name, p.successThreshold, p.failureThreshold)
	for _, child := range p.Children {
		clone.AddChild(child.Clone())
	}
	return clone
}

// RandomSelectorNode 随机选择节点 - 随机选择一个子节点执行
type RandomSelectorNode struct {
	*BaseNode
	executed bool
}

// NewRandomSelectorNode 创建随机选择节点
func NewRandomSelectorNode(name string) *RandomSelectorNode {
	return &RandomSelectorNode{
		BaseNode: NewBaseNode(name, CompositeNode),
		executed: false,
	}
}

// Execute 执行随机选择节点
func (r *RandomSelectorNode) Execute(ctx *ExecutionContext) NodeStatus {
	if len(r.Children) == 0 {
		r.Status = Failure
		return r.Status
	}

	// 如果还没有执行过，随机选择一个子节点
	if !r.executed {
		// 这里简化处理，实际可以使用更好的随机数生成器
		childIndex := int(ctx.StartTime.UnixNano()) % len(r.Children)
		selectedChild := r.Children[childIndex]
		r.Status = selectedChild.Execute(ctx)

		// 如果选中的子节点不是Running状态，标记为已执行
		if r.Status != Running {
			r.executed = true
		}
	} else {
		// 已经执行过，返回之前的状态
		return r.Status
	}

	return r.Status
}

// Reset 重置随机选择节点
func (r *RandomSelectorNode) Reset() {
	r.BaseNode.Reset()
	r.executed = false
}

// Clone 克隆节点
func (r *RandomSelectorNode) Clone() Node {
	clone := NewRandomSelectorNode(r.Name)
	for _, child := range r.Children {
		clone.AddChild(child.Clone())
	}
	return clone
}

// AddChild 为组合节点添加子节点的通用验证
func validateCompositeChild(parent Node, child Node) error {
	if parent == nil {
		return fmt.Errorf("parent node cannot be nil")
	}
	if child == nil {
		return fmt.Errorf("child node cannot be nil")
	}
	if parent.GetID() == child.GetID() {
		return fmt.Errorf("cannot add self as child")
	}
	return nil
}

// AddChild 为顺序节点添加子节点
func (s *SequenceNode) AddChild(child Node) error {
	if err := validateCompositeChild(s, child); err != nil {
		return err
	}
	return s.BaseNode.AddChild(child)
}

// AddChild 为选择节点添加子节点
func (sel *SelectorNode) AddChild(child Node) error {
	if err := validateCompositeChild(sel, child); err != nil {
		return err
	}
	return sel.BaseNode.AddChild(child)
}

// AddChild 为并行节点添加子节点
func (p *ParallelNode) AddChild(child Node) error {
	if err := validateCompositeChild(p, child); err != nil {
		return err
	}
	return p.BaseNode.AddChild(child)
}

// AddChild 为随机选择节点添加子节点
func (r *RandomSelectorNode) AddChild(child Node) error {
	if err := validateCompositeChild(r, child); err != nil {
		return err
	}
	return r.BaseNode.AddChild(child)
}
