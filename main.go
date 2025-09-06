package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("欢迎使用AI行为树核心库!")
	fmt.Println("========================================")

	// 检查命令行参数
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "examples":
			RunAllExamples()
		case "test":
			RunBasicTests()
		case "performance":
			RunPerformanceTest()
		default:
			printUsage()
		}
	} else {
		printUsage()
		fmt.Println("\n正在运行默认示例...")
		RunAllExamples()
	}
}

func printUsage() {
	fmt.Println("使用方法:")
	fmt.Println("  go run . examples     - 运行所有示例")
	fmt.Println("  go run . test        - 运行基础测试")
	fmt.Println("  go run . performance - 运行性能测试")
}

// RunBasicTests 运行基础测试
func RunBasicTests() {
	fmt.Println("=== 基础功能测试 ===")

	// 测试1: 基础节点创建和执行
	fmt.Println("测试1: 基础节点功能")
	testBasicNodes()

	// 测试2: 黑板功能
	fmt.Println("测试2: 黑板功能")
	testBlackBoard()

	// 测试3: 装饰节点功能
	fmt.Println("测试3: 装饰节点功能")
	testDecoratorNodes()

	// 测试4: AI节点功能
	fmt.Println("测试4: AI节点功能")
	testAINodes()

	fmt.Println("所有基础测试完成!")
}

func testBasicNodes() {
	// 成功节点测试
	successNode := NewSuccessNode("成功测试")
	tree := NewBehaviorTree(successNode)
	status := tree.Tick()
	assert(status == Success, "成功节点应该返回Success")

	// 失败节点测试
	failureNode := NewFailureNode("失败测试")
	tree = NewBehaviorTree(failureNode)
	status = tree.Tick()
	assert(status == Failure, "失败节点应该返回Failure")

	// 序列节点测试
	sequence := NewSequenceNode("序列测试")
	sequence.AddChild(NewSuccessNode("成功1"))
	sequence.AddChild(NewSuccessNode("成功2"))
	tree = NewBehaviorTree(sequence)
	status = tree.Tick()
	assert(status == Success, "全成功序列应该返回Success")

	sequence.AddChild(NewFailureNode("失败1"))
	tree = NewBehaviorTree(sequence)
	status = tree.Tick()
	assert(status == Failure, "含失败节点的序列应该返回Failure")

	fmt.Println("  ✓ 基础节点测试通过")
}

func testBlackBoard() {
	bb := NewBlackBoard()

	// 测试字符串
	bb.Set("name", "测试")
	value, exists := bb.GetString("name")
	assert(exists && value == "测试", "黑板字符串存取失败")

	// 测试整数
	bb.Set("count", 42)
	intValue, exists := bb.GetInt("count")
	assert(exists && intValue == 42, "黑板整数存取失败")

	// 测试布尔值
	bb.Set("flag", true)
	boolValue, exists := bb.GetBool("flag")
	assert(exists && boolValue == true, "黑板布尔值存取失败")

	// 测试删除
	bb.Delete("name")
	_, exists = bb.Get("name")
	assert(!exists, "黑板删除功能失败")

	fmt.Println("  ✓ 黑板功能测试通过")
}

func testDecoratorNodes() {
	// 测试反转节点
	successNode := NewSuccessNode("成功")
	inverter := NewInverterNode("反转", successNode)
	tree := NewBehaviorTree(inverter)
	status := tree.Tick()
	assert(status == Failure, "反转节点应该将Success转为Failure")

	// 测试重试节点
	failureNode := NewFailureNode("失败")
	retry := NewRetryNode("重试", failureNode, 2)
	tree = NewBehaviorTree(retry)
	status = tree.Tick()
	assert(status == Running || status == Failure, "重试节点应该返回Running或Failure")

	fmt.Println("  ✓ 装饰节点测试通过")
}

func testAINodes() {
	// 测试AI决策节点
	aiDecision := NewAIDecisionNode("AI决策", CreateSimpleAIDecision(
		func(inputs map[string]interface{}) NodeStatus {
			return Success
		},
	))

	tree := NewBehaviorTree(aiDecision)
	status := tree.Tick()
	assert(status == Success, "AI决策节点测试失败")

	// 检查置信度是否被设置
	confidence := aiDecision.GetConfidence()
	assert(confidence > 0, "AI节点置信度未正确设置")

	fmt.Println("  ✓ AI节点测试通过")
}

func assert(condition bool, message string) {
	if !condition {
		fmt.Printf("  ❌ 断言失败: %s\n", message)
		os.Exit(1)
	}
}

// RunPerformanceTest 运行性能测试
func RunPerformanceTest() {
	fmt.Println("=== 性能测试 ===")

	// 创建复杂的行为树
	root := createComplexBehaviorTree()
	tree := NewBehaviorTree(root)

	// 预热
	for i := 0; i < 100; i++ {
		tree.Tick()
		tree.Reset()
	}

	// 性能测试
	iterations := 10000
	start := time.Now()

	for i := 0; i < iterations; i++ {
		tree.Tick()
		tree.Reset()
	}

	duration := time.Since(start)
	avgTime := duration / time.Duration(iterations)

	fmt.Printf("执行 %d 次复杂行为树:\n", iterations)
	fmt.Printf("  总时间: %v\n", duration)
	fmt.Printf("  平均时间: %v\n", avgTime)
	fmt.Printf("  每秒执行: %.0f 次\n", float64(iterations)/duration.Seconds())

	// 内存测试
	fmt.Println("\n内存使用测试:")

	trees := make([]*BehaviorTree, 1000)
	start = time.Now()

	for i := 0; i < 1000; i++ {
		trees[i] = NewBehaviorTree(createComplexBehaviorTree())
	}

	creationTime := time.Since(start)
	fmt.Printf("  创建1000个复杂行为树耗时: %v\n", creationTime)

	// 并发测试
	fmt.Println("\n并发执行测试:")

	manager := NewBehaviorTreeManager()
	config := DefaultExecutionConfig()
	config.TickInterval = time.Millisecond
	config.EnableLogging = false

	concurrentTrees := 10
	for i := 0; i < concurrentTrees; i++ {
		engine := NewBehaviorTreeEngine(NewBehaviorTree(createSimpleBehaviorTree()), config)
		manager.AddTree(fmt.Sprintf("tree_%d", i), engine)
	}

	start = time.Now()
	manager.StartAll()
	time.Sleep(time.Second)
	manager.StopAll()
	duration = time.Since(start)

	fmt.Printf("  %d个行为树并发执行 %v\n", concurrentTrees, duration)

	// 输出统计信息
	stats := manager.GetAllStatistics()
	totalTicks := int64(0)
	for name, stat := range stats {
		ticks := int64(stat["total_ticks"].(float64))
		totalTicks += ticks
		fmt.Printf("    %s: %d ticks\n", name, ticks)
	}
	fmt.Printf("  总计: %d ticks\n", totalTicks)

	manager.Shutdown()
}

func createComplexBehaviorTree() Node {
	// 创建一个复杂的行为树用于性能测试
	root := NewSelectorNode("根选择器")

	// 分支1: AI决策分支
	aiSequence := NewSequenceNode("AI序列")
	aiDecision := NewAIDecisionNode("AI决策", CreateSimpleAIDecision(
		func(inputs map[string]interface{}) NodeStatus {
			// 模拟复杂的AI计算
			time.Sleep(time.Microsecond * 10)
			return Success
		},
	))
	aiAction := NewActionNode("AI行动", CreateSimpleAction(func() {
		// 简单行动
	}))

	aiSequence.AddChild(aiDecision)
	aiSequence.AddChild(aiAction)

	// 分支2: 装饰器分支
	decoratorSequence := NewSequenceNode("装饰器序列")
	baseAction := NewActionNode("基础行动", CreateSimpleAction(func() {}))
	retryDecorator := NewRetryNode("重试", baseAction, 3)
	cooldownDecorator := NewCooldownNode("冷却", retryDecorator, time.Millisecond)

	decoratorSequence.AddChild(cooldownDecorator)

	// 分支3: 并行分支
	parallel := NewParallelNode("并行", 2, 1)
	for i := 0; i < 3; i++ {
		action := NewActionNode(fmt.Sprintf("并行动作%d", i), CreateSimpleAction(func() {}))
		parallel.AddChild(action)
	}

	root.AddChild(aiSequence)
	root.AddChild(decoratorSequence)
	root.AddChild(parallel)

	return root
}

func createSimpleBehaviorTree() Node {
	// 创建简单的行为树用于并发测试
	sequence := NewSequenceNode("简单序列")

	condition := NewConditionNode("条件", func(ctx *ExecutionContext) bool {
		return true
	})

	action := NewActionNode("行动", CreateSimpleAction(func() {
		time.Sleep(time.Microsecond)
	}))

	sequence.AddChild(condition)
	sequence.AddChild(action)

	return sequence
}
