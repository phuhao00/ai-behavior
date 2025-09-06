package main

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// NodeStatus 表示节点的执行状态
type NodeStatus int

const (
	// Success 成功
	Success NodeStatus = iota
	// Failure 失败
	Failure
	// Running 运行中
	Running
	// Invalid 无效状态
	Invalid
)

func (s NodeStatus) String() string {
	switch s {
	case Success:
		return "Success"
	case Failure:
		return "Failure"
	case Running:
		return "Running"
	default:
		return "Invalid"
	}
}

// NodeType 节点类型
type NodeType int

const (
	// CompositeNode 组合节点
	CompositeNode NodeType = iota
	// DecoratorNode 装饰节点
	DecoratorNode
	// LeafNode 叶子节点
	LeafNode
	// AINode AI节点
	AINode
)

// BlackBoard 黑板系统，用于节点间数据共享
type BlackBoard struct {
	data map[string]interface{}
}

// NewBlackBoard 创建新的黑板
func NewBlackBoard() *BlackBoard {
	return &BlackBoard{
		data: make(map[string]interface{}),
	}
}

// Set 设置数据
func (bb *BlackBoard) Set(key string, value interface{}) {
	bb.data[key] = value
}

// Get 获取数据
func (bb *BlackBoard) Get(key string) (interface{}, bool) {
	value, exists := bb.data[key]
	return value, exists
}

// GetString 获取字符串数据
func (bb *BlackBoard) GetString(key string) (string, bool) {
	if value, exists := bb.data[key]; exists {
		if str, ok := value.(string); ok {
			return str, true
		}
	}
	return "", false
}

// GetInt 获取整数数据
func (bb *BlackBoard) GetInt(key string) (int, bool) {
	if value, exists := bb.data[key]; exists {
		if num, ok := value.(int); ok {
			return num, true
		}
	}
	return 0, false
}

// GetBool 获取布尔数据
func (bb *BlackBoard) GetBool(key string) (bool, bool) {
	if value, exists := bb.data[key]; exists {
		if b, ok := value.(bool); ok {
			return b, true
		}
	}
	return false, false
}

// Delete 删除数据
func (bb *BlackBoard) Delete(key string) {
	delete(bb.data, key)
}

// Clear 清空黑板
func (bb *BlackBoard) Clear() {
	bb.data = make(map[string]interface{})
}

// ExecutionContext 执行上下文
type ExecutionContext struct {
	BlackBoard *BlackBoard
	Context    context.Context
	StartTime  time.Time
	UserData   map[string]interface{}
}

// NewExecutionContext 创建新的执行上下文
func NewExecutionContext(ctx context.Context) *ExecutionContext {
	return &ExecutionContext{
		BlackBoard: NewBlackBoard(),
		Context:    ctx,
		StartTime:  time.Now(),
		UserData:   make(map[string]interface{}),
	}
}

// Node 行为树节点接口
type Node interface {
	// GetID 获取节点唯一标识
	GetID() string

	// GetName 获取节点名称
	GetName() string

	// GetType 获取节点类型
	GetType() NodeType

	// Execute 执行节点
	Execute(ctx *ExecutionContext) NodeStatus

	// Reset 重置节点状态
	Reset()

	// GetChildren 获取子节点
	GetChildren() []Node

	// AddChild 添加子节点
	AddChild(child Node) error

	// RemoveChild 移除子节点
	RemoveChild(child Node) bool

	// Clone 克隆节点
	Clone() Node
}

// BaseNode 基础节点实现
type BaseNode struct {
	ID       string
	Name     string
	Children []Node
	Status   NodeStatus
	NodeType NodeType
}

// NewBaseNode 创建基础节点
func NewBaseNode(name string, nodeType NodeType) *BaseNode {
	return &BaseNode{
		ID:       uuid.New().String(),
		Name:     name,
		Children: make([]Node, 0),
		Status:   Invalid,
		NodeType: nodeType,
	}
}

// GetID 获取节点ID
func (n *BaseNode) GetID() string {
	return n.ID
}

// GetName 获取节点名称
func (n *BaseNode) GetName() string {
	return n.Name
}

// GetType 获取节点类型
func (n *BaseNode) GetType() NodeType {
	return n.NodeType
}

// Reset 重置节点状态
func (n *BaseNode) Reset() {
	n.Status = Invalid
	for _, child := range n.Children {
		child.Reset()
	}
}

// GetChildren 获取子节点
func (n *BaseNode) GetChildren() []Node {
	return n.Children
}

// AddChild 添加子节点
func (n *BaseNode) AddChild(child Node) error {
	n.Children = append(n.Children, child)
	return nil
}

// RemoveChild 移除子节点
func (n *BaseNode) RemoveChild(child Node) bool {
	for i, c := range n.Children {
		if c.GetID() == child.GetID() {
			n.Children = append(n.Children[:i], n.Children[i+1:]...)
			return true
		}
	}
	return false
}

// BehaviorTree 行为树
type BehaviorTree struct {
	Root    Node
	Context *ExecutionContext
}

// NewBehaviorTree 创建新的行为树
func NewBehaviorTree(root Node) *BehaviorTree {
	return &BehaviorTree{
		Root:    root,
		Context: NewExecutionContext(context.Background()),
	}
}

// Tick 执行一次行为树
func (bt *BehaviorTree) Tick() NodeStatus {
	if bt.Root == nil {
		return Invalid
	}
	return bt.Root.Execute(bt.Context)
}

// Reset 重置行为树
func (bt *BehaviorTree) Reset() {
	if bt.Root != nil {
		bt.Root.Reset()
	}
}
