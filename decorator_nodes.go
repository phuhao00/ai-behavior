package main

import (
	"fmt"
	"time"
)

// InverterNode 反转节点 - 反转子节点的执行结果
type InverterNode struct {
	*BaseNode
	child Node
}

// NewInverterNode 创建反转节点
func NewInverterNode(name string, child Node) *InverterNode {
	node := &InverterNode{
		BaseNode: NewBaseNode(name, DecoratorNode),
		child:    child,
	}
	if child != nil {
		node.BaseNode.AddChild(child)
	}
	return node
}

// Execute 执行反转节点
func (i *InverterNode) Execute(ctx *ExecutionContext) NodeStatus {
	if i.child == nil {
		i.Status = Failure
		return i.Status
	}

	childStatus := i.child.Execute(ctx)
	switch childStatus {
	case Success:
		i.Status = Failure
	case Failure:
		i.Status = Success
	case Running:
		i.Status = Running
	default:
		i.Status = Failure
	}

	return i.Status
}

// SetChild 设置子节点
func (i *InverterNode) SetChild(child Node) {
	i.child = child
	i.Children = []Node{child}
}

// Clone 克隆节点
func (i *InverterNode) Clone() Node {
	var childClone Node
	if i.child != nil {
		childClone = i.child.Clone()
	}
	return NewInverterNode(i.Name, childClone)
}

// RepeaterNode 重复节点 - 重复执行子节点指定次数
type RepeaterNode struct {
	*BaseNode
	child        Node
	maxRepeats   int
	currentCount int
}

// NewRepeaterNode 创建重复节点
func NewRepeaterNode(name string, child Node, maxRepeats int) *RepeaterNode {
	node := &RepeaterNode{
		BaseNode:     NewBaseNode(name, DecoratorNode),
		child:        child,
		maxRepeats:   maxRepeats,
		currentCount: 0,
	}
	if child != nil {
		node.BaseNode.AddChild(child)
	}
	return node
}

// Execute 执行重复节点
func (r *RepeaterNode) Execute(ctx *ExecutionContext) NodeStatus {
	if r.child == nil {
		r.Status = Failure
		return r.Status
	}

	// 如果已经达到最大重复次数，返回成功
	if r.maxRepeats > 0 && r.currentCount >= r.maxRepeats {
		r.Status = Success
		return r.Status
	}

	childStatus := r.child.Execute(ctx)
	switch childStatus {
	case Success, Failure:
		r.currentCount++
		r.child.Reset() // 重置子节点以便下次执行

		// 检查是否达到最大重复次数
		if r.maxRepeats > 0 && r.currentCount >= r.maxRepeats {
			r.Status = Success
		} else {
			r.Status = Running // 继续重复
		}
	case Running:
		r.Status = Running
	default:
		r.Status = Failure
	}

	return r.Status
}

// Reset 重置重复节点
func (r *RepeaterNode) Reset() {
	r.BaseNode.Reset()
	r.currentCount = 0
}

// SetChild 设置子节点
func (r *RepeaterNode) SetChild(child Node) {
	r.child = child
	r.Children = []Node{child}
}

// Clone 克隆节点
func (r *RepeaterNode) Clone() Node {
	var childClone Node
	if r.child != nil {
		childClone = r.child.Clone()
	}
	return NewRepeaterNode(r.Name, childClone, r.maxRepeats)
}

// CooldownNode 冷却节点 - 在指定时间内阻止子节点重复执行
type CooldownNode struct {
	*BaseNode
	child        Node
	cooldownTime time.Duration
	lastExecuted time.Time
	hasExecuted  bool
}

// NewCooldownNode 创建冷却节点
func NewCooldownNode(name string, child Node, cooldownTime time.Duration) *CooldownNode {
	node := &CooldownNode{
		BaseNode:     NewBaseNode(name, DecoratorNode),
		child:        child,
		cooldownTime: cooldownTime,
		hasExecuted:  false,
	}
	if child != nil {
		node.BaseNode.AddChild(child)
	}
	return node
}

// Execute 执行冷却节点
func (c *CooldownNode) Execute(ctx *ExecutionContext) NodeStatus {
	if c.child == nil {
		c.Status = Failure
		return c.Status
	}

	now := time.Now()

	// 检查是否在冷却时间内
	if c.hasExecuted && now.Sub(c.lastExecuted) < c.cooldownTime {
		c.Status = Failure
		return c.Status
	}

	childStatus := c.child.Execute(ctx)

	// 记录执行时间
	if childStatus != Running {
		c.lastExecuted = now
		c.hasExecuted = true
	}

	c.Status = childStatus
	return c.Status
}

// Reset 重置冷却节点
func (c *CooldownNode) Reset() {
	c.BaseNode.Reset()
	c.hasExecuted = false
}

// SetChild 设置子节点
func (c *CooldownNode) SetChild(child Node) {
	c.child = child
	c.Children = []Node{child}
}

// Clone 克隆节点
func (c *CooldownNode) Clone() Node {
	var childClone Node
	if c.child != nil {
		childClone = c.child.Clone()
	}
	return NewCooldownNode(c.Name, childClone, c.cooldownTime)
}

// RetryNode 重试节点 - 子节点失败时重试指定次数
type RetryNode struct {
	*BaseNode
	child          Node
	maxRetries     int
	currentRetries int
}

// NewRetryNode 创建重试节点
func NewRetryNode(name string, child Node, maxRetries int) *RetryNode {
	node := &RetryNode{
		BaseNode:       NewBaseNode(name, DecoratorNode),
		child:          child,
		maxRetries:     maxRetries,
		currentRetries: 0,
	}
	if child != nil {
		node.BaseNode.AddChild(child)
	}
	return node
}

// Execute 执行重试节点
func (rt *RetryNode) Execute(ctx *ExecutionContext) NodeStatus {
	if rt.child == nil {
		rt.Status = Failure
		return rt.Status
	}

	childStatus := rt.child.Execute(ctx)
	switch childStatus {
	case Success:
		rt.currentRetries = 0 // 重置重试计数
		rt.Status = Success
	case Failure:
		if rt.currentRetries < rt.maxRetries {
			rt.currentRetries++
			rt.child.Reset()    // 重置子节点
			rt.Status = Running // 准备重试
		} else {
			rt.Status = Failure // 超过最大重试次数
		}
	case Running:
		rt.Status = Running
	default:
		rt.Status = Failure
	}

	return rt.Status
}

// Reset 重置重试节点
func (rt *RetryNode) Reset() {
	rt.BaseNode.Reset()
	rt.currentRetries = 0
}

// SetChild 设置子节点
func (rt *RetryNode) SetChild(child Node) {
	rt.child = child
	rt.Children = []Node{child}
}

// Clone 克隆节点
func (rt *RetryNode) Clone() Node {
	var childClone Node
	if rt.child != nil {
		childClone = rt.child.Clone()
	}
	return NewRetryNode(rt.Name, childClone, rt.maxRetries)
}

// TimeoutNode 超时节点 - 限制子节点执行时间
type TimeoutNode struct {
	*BaseNode
	child     Node
	timeout   time.Duration
	startTime time.Time
	isRunning bool
}

// NewTimeoutNode 创建超时节点
func NewTimeoutNode(name string, child Node, timeout time.Duration) *TimeoutNode {
	node := &TimeoutNode{
		BaseNode:  NewBaseNode(name, DecoratorNode),
		child:     child,
		timeout:   timeout,
		isRunning: false,
	}
	if child != nil {
		node.BaseNode.AddChild(child)
	}
	return node
}

// Execute 执行超时节点
func (t *TimeoutNode) Execute(ctx *ExecutionContext) NodeStatus {
	if t.child == nil {
		t.Status = Failure
		return t.Status
	}

	// 记录开始时间
	if !t.isRunning {
		t.startTime = time.Now()
		t.isRunning = true
	}

	// 检查是否超时
	if time.Since(t.startTime) > t.timeout {
		t.Status = Failure
		t.isRunning = false
		return t.Status
	}

	childStatus := t.child.Execute(ctx)
	switch childStatus {
	case Success, Failure:
		t.isRunning = false
		t.Status = childStatus
	case Running:
		t.Status = Running
	default:
		t.isRunning = false
		t.Status = Failure
	}

	return t.Status
}

// Reset 重置超时节点
func (t *TimeoutNode) Reset() {
	t.BaseNode.Reset()
	t.isRunning = false
}

// SetChild 设置子节点
func (t *TimeoutNode) SetChild(child Node) {
	t.child = child
	t.Children = []Node{child}
}

// Clone 克隆节点
func (t *TimeoutNode) Clone() Node {
	var childClone Node
	if t.child != nil {
		childClone = t.child.Clone()
	}
	return NewTimeoutNode(t.Name, childClone, t.timeout)
}

// 装饰节点添加子节点的验证
func validateDecoratorChild(parent Node, child Node) error {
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

// AddChild 装饰节点通常只能有一个子节点
func (i *InverterNode) AddChild(child Node) error {
	if err := validateDecoratorChild(i, child); err != nil {
		return err
	}
	if len(i.Children) > 0 {
		return fmt.Errorf("decorator node can only have one child")
	}
	i.SetChild(child)
	return nil
}

func (r *RepeaterNode) AddChild(child Node) error {
	if err := validateDecoratorChild(r, child); err != nil {
		return err
	}
	if len(r.Children) > 0 {
		return fmt.Errorf("decorator node can only have one child")
	}
	r.SetChild(child)
	return nil
}

func (c *CooldownNode) AddChild(child Node) error {
	if err := validateDecoratorChild(c, child); err != nil {
		return err
	}
	if len(c.Children) > 0 {
		return fmt.Errorf("decorator node can only have one child")
	}
	c.SetChild(child)
	return nil
}

func (rt *RetryNode) AddChild(child Node) error {
	if err := validateDecoratorChild(rt, child); err != nil {
		return err
	}
	if len(rt.Children) > 0 {
		return fmt.Errorf("decorator node can only have one child")
	}
	rt.SetChild(child)
	return nil
}

func (t *TimeoutNode) AddChild(child Node) error {
	if err := validateDecoratorChild(t, child); err != nil {
		return err
	}
	if len(t.Children) > 0 {
		return fmt.Errorf("decorator node can only have one child")
	}
	t.SetChild(child)
	return nil
}
