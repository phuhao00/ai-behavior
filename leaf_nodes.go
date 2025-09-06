package main

import (
	"fmt"
	"time"
)

// ActionFunc 动作函数类型
type ActionFunc func(ctx *ExecutionContext) NodeStatus

// ConditionFunc 条件函数类型
type ConditionFunc func(ctx *ExecutionContext) bool

// ActionNode 动作节点 - 执行具体的行为
type ActionNode struct {
	*BaseNode
	action ActionFunc
}

// NewActionNode 创建动作节点
func NewActionNode(name string, action ActionFunc) *ActionNode {
	return &ActionNode{
		BaseNode: NewBaseNode(name, LeafNode),
		action:   action,
	}
}

// Execute 执行动作节点
func (a *ActionNode) Execute(ctx *ExecutionContext) NodeStatus {
	if a.action == nil {
		a.Status = Failure
		return a.Status
	}

	a.Status = a.action(ctx)
	return a.Status
}

// Clone 克隆节点
func (a *ActionNode) Clone() Node {
	return NewActionNode(a.Name, a.action)
}

// ConditionNode 条件节点 - 检查特定条件
type ConditionNode struct {
	*BaseNode
	condition ConditionFunc
}

// NewConditionNode 创建条件节点
func NewConditionNode(name string, condition ConditionFunc) *ConditionNode {
	return &ConditionNode{
		BaseNode:  NewBaseNode(name, LeafNode),
		condition: condition,
	}
}

// Execute 执行条件节点
func (c *ConditionNode) Execute(ctx *ExecutionContext) NodeStatus {
	if c.condition == nil {
		c.Status = Failure
		return c.Status
	}

	if c.condition(ctx) {
		c.Status = Success
	} else {
		c.Status = Failure
	}

	return c.Status
}

// Clone 克隆节点
func (c *ConditionNode) Clone() Node {
	return NewConditionNode(c.Name, c.condition)
}

// WaitNode 等待节点 - 等待指定时间
type WaitNode struct {
	*BaseNode
	duration  time.Duration
	startTime time.Time
	started   bool
}

// NewWaitNode 创建等待节点
func NewWaitNode(name string, duration time.Duration) *WaitNode {
	return &WaitNode{
		BaseNode: NewBaseNode(name, LeafNode),
		duration: duration,
		started:  false,
	}
}

// Execute 执行等待节点
func (w *WaitNode) Execute(ctx *ExecutionContext) NodeStatus {
	if !w.started {
		w.startTime = time.Now()
		w.started = true
	}

	if time.Since(w.startTime) >= w.duration {
		w.Status = Success
		w.started = false // 重置状态
	} else {
		w.Status = Running
	}

	return w.Status
}

// Reset 重置等待节点
func (w *WaitNode) Reset() {
	w.BaseNode.Reset()
	w.started = false
}

// Clone 克隆节点
func (w *WaitNode) Clone() Node {
	return NewWaitNode(w.Name, w.duration)
}

// LogNode 日志节点 - 输出日志信息
type LogNode struct {
	*BaseNode
	message string
	level   string
}

// NewLogNode 创建日志节点
func NewLogNode(name string, message string, level string) *LogNode {
	return &LogNode{
		BaseNode: NewBaseNode(name, LeafNode),
		message:  message,
		level:    level,
	}
}

// Execute 执行日志节点
func (l *LogNode) Execute(ctx *ExecutionContext) NodeStatus {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] [%s] %s: %s\n", timestamp, l.level, l.Name, l.message)

	l.Status = Success
	return l.Status
}

// Clone 克隆节点
func (l *LogNode) Clone() Node {
	return NewLogNode(l.Name, l.message, l.level)
}

// BlackBoardSetNode 黑板设置节点 - 向黑板写入数据
type BlackBoardSetNode struct {
	*BaseNode
	key   string
	value interface{}
}

// NewBlackBoardSetNode 创建黑板设置节点
func NewBlackBoardSetNode(name string, key string, value interface{}) *BlackBoardSetNode {
	return &BlackBoardSetNode{
		BaseNode: NewBaseNode(name, LeafNode),
		key:      key,
		value:    value,
	}
}

// Execute 执行黑板设置节点
func (b *BlackBoardSetNode) Execute(ctx *ExecutionContext) NodeStatus {
	if b.key == "" {
		b.Status = Failure
		return b.Status
	}

	ctx.BlackBoard.Set(b.key, b.value)
	b.Status = Success
	return b.Status
}

// Clone 克隆节点
func (b *BlackBoardSetNode) Clone() Node {
	return NewBlackBoardSetNode(b.Name, b.key, b.value)
}

// BlackBoardCheckNode 黑板检查节点 - 检查黑板中的数据
type BlackBoardCheckNode struct {
	*BaseNode
	key           string
	expectedValue interface{}
	checkExists   bool // 如果为true，只检查key是否存在
}

// NewBlackBoardCheckNode 创建黑板检查节点
func NewBlackBoardCheckNode(name string, key string, expectedValue interface{}, checkExists bool) *BlackBoardCheckNode {
	return &BlackBoardCheckNode{
		BaseNode:      NewBaseNode(name, LeafNode),
		key:           key,
		expectedValue: expectedValue,
		checkExists:   checkExists,
	}
}

// Execute 执行黑板检查节点
func (b *BlackBoardCheckNode) Execute(ctx *ExecutionContext) NodeStatus {
	if b.key == "" {
		b.Status = Failure
		return b.Status
	}

	value, exists := ctx.BlackBoard.Get(b.key)

	if b.checkExists {
		// 只检查是否存在
		if exists {
			b.Status = Success
		} else {
			b.Status = Failure
		}
	} else {
		// 检查值是否匹配
		if exists && value == b.expectedValue {
			b.Status = Success
		} else {
			b.Status = Failure
		}
	}

	return b.Status
}

// Clone 克隆节点
func (b *BlackBoardCheckNode) Clone() Node {
	return NewBlackBoardCheckNode(b.Name, b.key, b.expectedValue, b.checkExists)
}

// SuccessNode 成功节点 - 总是返回成功
type SuccessNode struct {
	*BaseNode
}

// NewSuccessNode 创建成功节点
func NewSuccessNode(name string) *SuccessNode {
	return &SuccessNode{
		BaseNode: NewBaseNode(name, LeafNode),
	}
}

// Execute 执行成功节点
func (s *SuccessNode) Execute(ctx *ExecutionContext) NodeStatus {
	s.Status = Success
	return s.Status
}

// Clone 克隆节点
func (s *SuccessNode) Clone() Node {
	return NewSuccessNode(s.Name)
}

// FailureNode 失败节点 - 总是返回失败
type FailureNode struct {
	*BaseNode
}

// NewFailureNode 创建失败节点
func NewFailureNode(name string) *FailureNode {
	return &FailureNode{
		BaseNode: NewBaseNode(name, LeafNode),
	}
}

// Execute 执行失败节点
func (f *FailureNode) Execute(ctx *ExecutionContext) NodeStatus {
	f.Status = Failure
	return f.Status
}

// Clone 克隆节点
func (f *FailureNode) Clone() Node {
	return NewFailureNode(f.Name)
}

// RunningNode 运行节点 - 总是返回运行中状态
type RunningNode struct {
	*BaseNode
}

// NewRunningNode 创建运行节点
func NewRunningNode(name string) *RunningNode {
	return &RunningNode{
		BaseNode: NewBaseNode(name, LeafNode),
	}
}

// Execute 执行运行节点
func (r *RunningNode) Execute(ctx *ExecutionContext) NodeStatus {
	r.Status = Running
	return r.Status
}

// Clone 克隆节点
func (r *RunningNode) Clone() Node {
	return NewRunningNode(r.Name)
}

// 预定义的常用动作函数

// CreateSimpleAction 创建简单动作函数
func CreateSimpleAction(actionFunc func()) ActionFunc {
	return func(ctx *ExecutionContext) NodeStatus {
		actionFunc()
		return Success
	}
}

// CreateAsyncAction 创建异步动作函数
func CreateAsyncAction(actionFunc func() bool) ActionFunc {
	return func(ctx *ExecutionContext) NodeStatus {
		if actionFunc() {
			return Success
		}
		return Failure
	}
}

// CreateConditionWithContext 创建带上下文的条件函数
func CreateConditionWithContext(conditionFunc func(*ExecutionContext) bool) ConditionFunc {
	return conditionFunc
}

// CreateSimpleCondition 创建简单条件函数
func CreateSimpleCondition(conditionFunc func() bool) ConditionFunc {
	return func(ctx *ExecutionContext) bool {
		return conditionFunc()
	}
}

// 预定义的常用条件函数

// IsKeyExists 检查黑板中是否存在指定键
func IsKeyExists(key string) ConditionFunc {
	return func(ctx *ExecutionContext) bool {
		_, exists := ctx.BlackBoard.Get(key)
		return exists
	}
}

// IsValueEquals 检查黑板中指定键的值是否等于期望值
func IsValueEquals(key string, expectedValue interface{}) ConditionFunc {
	return func(ctx *ExecutionContext) bool {
		value, exists := ctx.BlackBoard.Get(key)
		return exists && value == expectedValue
	}
}

// IsElapsedTime 检查是否已经过去了指定的时间
func IsElapsedTime(duration time.Duration) ConditionFunc {
	return func(ctx *ExecutionContext) bool {
		return time.Since(ctx.StartTime) >= duration
	}
}

// 叶子节点不能添加子节点的实现
func (a *ActionNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (c *ConditionNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (w *WaitNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (l *LogNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (b *BlackBoardSetNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (b *BlackBoardCheckNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (s *SuccessNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (f *FailureNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}

func (r *RunningNode) AddChild(child Node) error {
	return fmt.Errorf("leaf node cannot have children")
}
