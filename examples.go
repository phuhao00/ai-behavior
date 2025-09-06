package main

import (
	"fmt"
	"math/rand"
	"time"
)

// 示例1: 基本的行为树构建和执行
func ExampleBasicBehaviorTree() {
	fmt.Println("=== 基本行为树示例 ===")

	// 创建动作节点
	greetAction := NewActionNode("打招呼", CreateSimpleAction(func() {
		fmt.Println("你好！")
	}))

	checkTimeCondition := NewConditionNode("检查时间", func(ctx *ExecutionContext) bool {
		hour := time.Now().Hour()
		return hour >= 9 && hour <= 18 // 工作时间
	})

	workAction := NewActionNode("开始工作", CreateSimpleAction(func() {
		fmt.Println("开始工作...")
	}))

	restAction := NewActionNode("休息", CreateSimpleAction(func() {
		fmt.Println("现在是休息时间")
	}))

	// 创建选择器：根据时间选择工作或休息
	timeSelector := NewSelectorNode("时间选择器")

	// 创建工作序列
	workSequence := NewSequenceNode("工作序列")
	workSequence.AddChild(checkTimeCondition)
	workSequence.AddChild(workAction)

	timeSelector.AddChild(workSequence)
	timeSelector.AddChild(restAction)

	// 创建主序列
	mainSequence := NewSequenceNode("主序列")
	mainSequence.AddChild(greetAction)
	mainSequence.AddChild(timeSelector)

	// 创建行为树
	tree := NewBehaviorTree(mainSequence)

	// 执行行为树
	status := tree.Tick()
	fmt.Printf("执行结果: %s\n\n", status.String())
}

// 示例2: AI决策节点的使用
func ExampleAIDecisionTree() {
	fmt.Println("=== AI决策树示例 ===")

	// 创建AI决策节点
	aiDecision := NewAIDecisionNode("智能决策", CreateContextAwareDecision(
		func(ctx *ExecutionContext, inputs map[string]interface{}) (NodeStatus, float64) {
			// 模拟AI决策逻辑
			elapsedTime, _ := inputs["elapsed_time"].(float64)

			if elapsedTime < 1.0 {
				return Success, 0.8
			} else if elapsedTime < 3.0 {
				return Running, 0.6
			}
			return Failure, 0.3
		},
	))

	smartAction := NewActionNode("智能行动", func(ctx *ExecutionContext) NodeStatus {
		if confidence, exists := ctx.BlackBoard.Get("ai_confidence"); exists {
			fmt.Printf("基于AI决策执行行动，置信度: %.2f\n", confidence)
		}
		return Success
	})

	fallbackAction := NewActionNode("备用方案", CreateSimpleAction(func() {
		fmt.Println("执行备用方案")
	}))

	// 创建AI权重选择器
	aiSelector := NewAIWeightedSelectorNode("AI选择器",
		func(ctx *ExecutionContext, node Node) float64 {
			// 根据节点名称返回不同的评估分数
			switch node.GetName() {
			case "智能行动":
				return 0.8
			case "备用方案":
				return 0.2
			default:
				return 0.1
			}
		})

	aiSelector.AddWeightedOption(smartAction, 1.0, "smart")
	aiSelector.AddWeightedOption(fallbackAction, 0.3, "fallback")

	// 创建主序列
	mainSequence := NewSequenceNode("AI主序列")
	mainSequence.AddChild(aiDecision)
	mainSequence.AddChild(aiSelector)

	// 创建行为树
	tree := NewBehaviorTree(mainSequence)

	// 执行行为树
	for i := 0; i < 3; i++ {
		fmt.Printf("第 %d 次执行:\n", i+1)
		status := tree.Tick()
		fmt.Printf("执行结果: %s\n", status.String())
		time.Sleep(time.Second)
		tree.Reset()
	}
	fmt.Println()
}

// 示例3: 装饰节点的使用
func ExampleDecoratorNodes() {
	fmt.Println("=== 装饰节点示例 ===")

	// 基础动作
	baseAction := NewActionNode("基础动作", func(ctx *ExecutionContext) NodeStatus {
		fmt.Println("执行基础动作")
		// 随机成功或失败
		if rand.Float32() > 0.7 {
			return Failure
		}
		return Success
	})

	// 重试装饰器
	retryAction := NewRetryNode("重试装饰器", baseAction, 3)

	// 冷却装饰器
	cooldownAction := NewCooldownNode("冷却装饰器", retryAction, time.Second*2)

	// 反转装饰器
	invertedAction := NewInverterNode("反转装饰器", cooldownAction)

	// 创建行为树
	tree := NewBehaviorTree(invertedAction)

	// 执行多次以展示装饰器效果
	for i := 0; i < 5; i++ {
		fmt.Printf("第 %d 次执行:\n", i+1)
		status := tree.Tick()
		fmt.Printf("最终结果: %s\n", status.String())
		time.Sleep(time.Millisecond * 500)
		fmt.Println()
	}
}

// 示例4: 并行节点和黑板使用
func ExampleParallelAndBlackboard() {
	fmt.Println("=== 并行节点和黑板示例 ===")

	// 创建设置黑板数据的动作
	setHealthAction := NewActionNode("设置生命值", func(ctx *ExecutionContext) NodeStatus {
		health := rand.Intn(100) + 1
		ctx.BlackBoard.Set("health", health)
		fmt.Printf("设置生命值: %d\n", health)
		return Success
	})

	setEnergyAction := NewActionNode("设置能量值", func(ctx *ExecutionContext) NodeStatus {
		energy := rand.Intn(100) + 1
		ctx.BlackBoard.Set("energy", energy)
		fmt.Printf("设置能量值: %d\n", energy)
		return Success
	})

	// 检查生命值的条件
	healthCheckCondition := NewConditionNode("生命值检查", func(ctx *ExecutionContext) bool {
		if health, exists := ctx.BlackBoard.GetInt("health"); exists {
			return health > 50
		}
		return false
	})

	// 检查能量值的条件
	energyCheckCondition := NewConditionNode("能量值检查", func(ctx *ExecutionContext) bool {
		if energy, exists := ctx.BlackBoard.GetInt("energy"); exists {
			return energy > 30
		}
		return false
	})

	// 战斗动作
	fightAction := NewActionNode("战斗", CreateSimpleAction(func() {
		fmt.Println("开始战斗！")
	}))

	// 休息动作
	restAction := NewActionNode("休息", CreateSimpleAction(func() {
		fmt.Println("需要休息...")
	}))

	// 创建并行节点来同时设置数据
	parallelSetup := NewParallelNode("并行设置", 2, 1) // 需要2个成功，1个失败就失败
	parallelSetup.AddChild(setHealthAction)
	parallelSetup.AddChild(setEnergyAction)

	// 创建条件检查序列
	conditionSequence := NewSequenceNode("条件检查")
	conditionSequence.AddChild(healthCheckCondition)
	conditionSequence.AddChild(energyCheckCondition)

	// 创建行动选择器
	actionSelector := NewSelectorNode("行动选择")

	// 战斗序列
	fightSequence := NewSequenceNode("战斗序列")
	fightSequence.AddChild(conditionSequence)
	fightSequence.AddChild(fightAction)

	actionSelector.AddChild(fightSequence)
	actionSelector.AddChild(restAction)

	// 主序列
	mainSequence := NewSequenceNode("主序列")
	mainSequence.AddChild(parallelSetup)
	mainSequence.AddChild(actionSelector)

	// 创建行为树
	tree := NewBehaviorTree(mainSequence)

	// 执行多次
	for i := 0; i < 3; i++ {
		fmt.Printf("第 %d 次执行:\n", i+1)
		status := tree.Tick()
		fmt.Printf("最终结果: %s\n", status.String())
		tree.Reset()
		fmt.Println()
	}
}

// 示例5: AI模式匹配节点
func ExampleAIPatternMatching() {
	fmt.Println("=== AI模式匹配示例 ===")

	// 创建AI模式匹配节点
	patternMatcher := NewAIPatternMatchNode("战斗模式匹配")

	// 添加攻击模式
	attackPattern := AIPattern{
		Name:        "攻击模式",
		Description: "当生命值高且敌人较弱时使用攻击策略",
		Conditions: map[string]interface{}{
			"health":      "high",
			"enemy_power": "low",
			"weapon":      "available",
		},
		Weight: 0.8,
		Action: func(ctx *ExecutionContext) NodeStatus {
			fmt.Println("执行攻击策略：主动进攻！")
			return Success
		},
	}

	// 添加防御模式
	defensePattern := AIPattern{
		Name:        "防御模式",
		Description: "当生命值低或敌人强大时使用防御策略",
		Conditions: map[string]interface{}{
			"health":      "low",
			"enemy_power": "high",
		},
		Weight: 0.9,
		Action: func(ctx *ExecutionContext) NodeStatus {
			fmt.Println("执行防御策略：谨慎防守！")
			return Success
		},
	}

	// 添加逃跑模式
	escapePattern := AIPattern{
		Name:        "逃跑模式",
		Description: "当情况危急时选择撤退",
		Conditions: map[string]interface{}{
			"health":      "critical",
			"enemy_power": "*", // 通配符匹配
		},
		Weight: 1.0,
		Action: func(ctx *ExecutionContext) NodeStatus {
			fmt.Println("执行逃跑策略：战略撤退！")
			return Success
		},
	}

	patternMatcher.AddPattern(attackPattern)
	patternMatcher.AddPattern(defensePattern)
	patternMatcher.AddPattern(escapePattern)

	// 创建行为树
	tree := NewBehaviorTree(patternMatcher)

	// 模拟不同的游戏状态
	scenarios := []map[string]interface{}{
		{"health": "high", "enemy_power": "low", "weapon": "available"},
		{"health": "low", "enemy_power": "high"},
		{"health": "critical", "enemy_power": "medium"},
	}

	for i, scenario := range scenarios {
		fmt.Printf("场景 %d:\n", i+1)

		// 设置黑板数据
		for key, value := range scenario {
			tree.Context.BlackBoard.Set(key, value)
			fmt.Printf("  %s: %s\n", key, value)
		}

		// 执行行为树
		status := tree.Tick()
		fmt.Printf("  执行结果: %s\n", status.String())

		tree.Reset()
		tree.Context.BlackBoard.Clear()
		fmt.Println()
	}
}

// 示例6: 使用执行引擎
func ExampleBehaviorTreeEngine() {
	fmt.Println("=== 行为树执行引擎示例 ===")

	// 创建一个简单的行为树
	logAction := NewActionNode("日志记录", func(ctx *ExecutionContext) NodeStatus {
		count, _ := ctx.BlackBoard.GetInt("counter")
		count++
		ctx.BlackBoard.Set("counter", count)
		fmt.Printf("执行计数: %d\n", count)

		// 执行5次后成功
		if count >= 5 {
			return Success
		}
		return Running
	})

	waitNode := NewWaitNode("等待", time.Millisecond*100)

	sequence := NewSequenceNode("计数序列")
	sequence.AddChild(logAction)
	sequence.AddChild(waitNode)

	tree := NewBehaviorTree(sequence)
	tree.Context.BlackBoard.Set("counter", 0)

	// 创建执行引擎配置
	config := DefaultExecutionConfig()
	config.TickInterval = time.Millisecond * 200
	config.EnableLogging = false // 关闭引擎自带的日志

	// 创建执行引擎
	engine := NewBehaviorTreeEngine(tree, config)

	// 设置回调
	engine.SetCallbacks(
		func(status NodeStatus, duration time.Duration) {
			// Tick回调
		},
		func() { fmt.Println("引擎启动") },
		func() { fmt.Println("引擎停止") },
		nil, nil,
		func(err error) { fmt.Printf("引擎错误: %v\n", err) },
	)

	// 启动引擎
	engine.Start()

	// 运行一段时间
	time.Sleep(time.Second * 2)

	// 停止引擎
	engine.Stop()

	// 输出统计信息
	stats := engine.GetStatistics()
	fmt.Printf("执行统计:\n")
	fmt.Printf("  总Tick数: %.0f\n", stats["total_ticks"])
	fmt.Printf("  成功率: %.2f%%\n", stats["success_rate"].(float64)*100)
	fmt.Printf("  平均Tick时间: %.0f毫秒\n", stats["average_tick_time"])
	fmt.Println()
}

// RunAllExamples 运行所有示例
func RunAllExamples() {
	fmt.Println("开始运行行为树示例...")
	fmt.Println()

	ExampleBasicBehaviorTree()
	time.Sleep(time.Millisecond * 500)

	ExampleAIDecisionTree()
	time.Sleep(time.Millisecond * 500)

	ExampleDecoratorNodes()
	time.Sleep(time.Millisecond * 500)

	ExampleParallelAndBlackboard()
	time.Sleep(time.Millisecond * 500)

	ExampleAIPatternMatching()
	time.Sleep(time.Millisecond * 500)

	ExampleBehaviorTreeEngine()

	fmt.Println("所有示例运行完成！")
}
