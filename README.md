# AI行为树核心库

一个功能强大的Go语言行为树库，融合了现代AI功能，支持智能决策和上下文感知的行为树执行。

## 🌟 特性

- **完整的行为树节点类型**: 支持组合节点、装饰节点、叶子节点和AI节点
- **AI智能决策**: 集成AI决策节点，支持基于上下文的智能判断
- **灵活的执行引擎**: 支持单步、连续和基于时间的执行模式
- **黑板系统**: 内置数据共享机制，支持节点间的信息传递
- **并发执行**: 支持并行节点和多行为树并发管理
- **调试支持**: 提供调试节点和执行统计功能
- **高性能**: 优化的执行引擎，支持高频率的行为树执行

## 🏗️ 架构设计

```
行为树核心架构
├── 基础接口 (Node, ExecutionContext, BlackBoard)
├── 节点类型
│   ├── 组合节点 (Sequence, Selector, Parallel, RandomSelector)
│   ├── 装饰节点 (Inverter, Repeater, Cooldown, Retry, Timeout)
│   ├── 叶子节点 (Action, Condition, Wait, Log, BlackBoardSet/Check)
│   └── AI节点 (AIDecision, AIWeightedSelector, AIPatternMatch)
├── 执行引擎 (BehaviorTreeEngine)
├── 管理器 (BehaviorTreeManager)
└── 调试工具 (DebugNode, ExecutionStatistics)
```

## 🚀 快速开始

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd ai-behavior

# 安装依赖
go mod tidy
```

### 基础使用

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    // 1. 创建动作节点
    greetAction := NewActionNode("打招呼", CreateSimpleAction(func() {
        fmt.Println("你好！")
    }))

    // 2. 创建条件节点
    condition := NewConditionNode("检查时间", func(ctx *ExecutionContext) bool {
        hour := time.Now().Hour()
        return hour >= 9 && hour <= 18
    })

    // 3. 创建序列节点
    sequence := NewSequenceNode("主序列")
    sequence.AddChild(condition)
    sequence.AddChild(greetAction)

    // 4. 创建行为树
    tree := NewBehaviorTree(sequence)

    // 5. 执行行为树
    status := tree.Tick()
    fmt.Printf("执行结果: %s\n", status)
}
```

### AI决策使用

```go
// 创建AI决策节点
aiDecision := NewAIDecisionNode("智能决策", CreateContextAwareDecision(
    func(ctx *ExecutionContext, inputs map[string]interface{}) (NodeStatus, float64) {
        // 基于上下文进行AI决策
        elapsedTime := inputs["elapsed_time"].(float64)
        
        if elapsedTime < 1.0 {
            return Success, 0.9  // 高置信度成功
        }
        return Failure, 0.3
    },
))

// 创建AI权重选择器
aiSelector := NewAIWeightedSelectorNode("AI选择器", 
    func(ctx *ExecutionContext, node Node) float64 {
        // 返回节点的评估分数
        return 0.8
    })

// 添加带权重的选项
aiSelector.AddWeightedOption(actionA, 1.0, "选项A")
aiSelector.AddWeightedOption(actionB, 0.5, "选项B")
```

## 📚 详细文档

### 节点类型详解

#### 1. 组合节点 (Composite Nodes)

- **SequenceNode (序列节点)**: 按顺序执行子节点，直到有一个失败或全部成功
- **SelectorNode (选择节点)**: 按顺序执行子节点，直到有一个成功或全部失败
- **ParallelNode (并行节点)**: 同时执行所有子节点，支持成功/失败阈值
- **RandomSelectorNode (随机选择节点)**: 随机选择一个子节点执行

#### 2. 装饰节点 (Decorator Nodes)

- **InverterNode (反转节点)**: 反转子节点的执行结果
- **RepeaterNode (重复节点)**: 重复执行子节点指定次数
- **CooldownNode (冷却节点)**: 在指定时间内阻止子节点重复执行
- **RetryNode (重试节点)**: 子节点失败时重试指定次数
- **TimeoutNode (超时节点)**: 限制子节点的执行时间

#### 3. 叶子节点 (Leaf Nodes)

- **ActionNode (动作节点)**: 执行具体的行为操作
- **ConditionNode (条件节点)**: 检查特定条件
- **WaitNode (等待节点)**: 等待指定时间
- **LogNode (日志节点)**: 输出日志信息
- **BlackBoardSetNode/BlackBoardCheckNode**: 黑板数据操作节点

#### 4. AI节点 (AI Nodes)

- **AIDecisionNode (AI决策节点)**: 基于上下文进行智能决策
- **AIWeightedSelectorNode (AI权重选择器)**: 基于AI评估选择最合适的子节点
- **AIPatternMatchNode (AI模式匹配节点)**: 基于模式匹配进行条件判断

### 黑板系统

黑板系统提供了节点间的数据共享机制：

```go
// 设置数据
ctx.BlackBoard.Set("health", 100)
ctx.BlackBoard.Set("position", "forest")

// 获取数据
health, exists := ctx.BlackBoard.GetInt("health")
position, exists := ctx.BlackBoard.GetString("position")

// 检查数据存在性
exists := ctx.BlackBoard.Get("key")
```

### 执行引擎

执行引擎提供了多种执行模式和完整的生命周期管理：

```go
// 创建执行配置
config := &ExecutionConfig{
    Mode:          Continuous,
    TickInterval:  time.Millisecond * 16,
    MaxIterations: 1000,
    Timeout:       time.Second * 30,
    EnableLogging: true,
}

// 创建执行引擎
engine := NewBehaviorTreeEngine(tree, config)

// 设置回调
engine.SetCallbacks(
    func(status NodeStatus, duration time.Duration) {
        // Tick回调
    },
    func() { fmt.Println("开始") },
    func() { fmt.Println("停止") },
    func() { fmt.Println("暂停") },
    func() { fmt.Println("恢复") },
    func(err error) { fmt.Printf("错误: %v", err) },
)

// 启动引擎
engine.Start()

// 获取统计信息
stats := engine.GetStatistics()
```

### 多行为树管理

使用BehaviorTreeManager管理多个行为树：

```go
manager := NewBehaviorTreeManager()

// 添加行为树
engine1 := NewBehaviorTreeEngine(tree1, config)
manager.AddTree("ai_agent_1", engine1)

engine2 := NewBehaviorTreeEngine(tree2, config)
manager.AddTree("ai_agent_2", engine2)

// 启动所有行为树
manager.StartAll()

// 获取所有统计信息
allStats := manager.GetAllStatistics()

// 关闭管理器
manager.Shutdown()
```

## 🔧 运行示例

```bash
# 运行所有示例
go run . examples

# 运行基础测试
go run . test

# 运行性能测试
go run . performance
```

## 📊 性能指标

在现代硬件上的性能表现：

- **单次Tick执行**: ~1-10微秒
- **复杂行为树执行**: ~100微秒
- **并发执行**: 支持数百个行为树同时运行
- **内存使用**: 每个基础节点约100-200字节

## 🎯 使用场景

- **游戏AI**: NPC行为控制、敌人AI、游戏逻辑
- **机器人控制**: 自动化决策、任务执行
- **工作流系统**: 业务流程自动化
- **智能系统**: 基于规则的专家系统

## 🔄 扩展开发

### 自定义节点

```go
// 实现Node接口
type CustomNode struct {
    *BaseNode
    // 自定义字段
}

func (n *CustomNode) Execute(ctx *ExecutionContext) NodeStatus {
    // 自定义执行逻辑
    return Success
}

func (n *CustomNode) Clone() Node {
    // 克隆逻辑
    return &CustomNode{BaseNode: n.BaseNode}
}
```

### 自定义AI决策函数

```go
func MyAIDecision(ctx *ExecutionContext, inputs map[string]interface{}) (NodeStatus, map[string]interface{}) {
    // 实现自定义AI逻辑
    // 可以集成机器学习模型、神经网络等
    
    confidence := calculateConfidence(inputs)
    decision := makeDecision(inputs)
    
    outputs := map[string]interface{}{
        "confidence": confidence,
        "decision_reason": "基于经验的判断",
    }
    
    return decision, outputs
}
```

## 🤝 贡献指南

1. Fork项目
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建Pull Request

## 📄 许可证

本项目采用MIT许可证。详见 [LICENSE](LICENSE) 文件。

## 🙏 致谢

感谢所有为行为树技术和AI决策系统发展做出贡献的开发者和研究者。

---

**享受使用AI行为树核心库的乐趣！** 🎉
