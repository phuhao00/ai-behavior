package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ExecutionMode 执行模式
type ExecutionMode int

const (
	// SingleStep 单步执行
	SingleStep ExecutionMode = iota
	// Continuous 持续执行
	Continuous
	// TimeBased 基于时间执行
	TimeBased
)

// ExecutionConfig 执行配置
type ExecutionConfig struct {
	Mode          ExecutionMode
	TickInterval  time.Duration
	MaxIterations int
	Timeout       time.Duration
	EnableLogging bool
	LogLevel      string
}

// DefaultExecutionConfig 默认执行配置
func DefaultExecutionConfig() *ExecutionConfig {
	return &ExecutionConfig{
		Mode:          Continuous,
		TickInterval:  time.Millisecond * 16, // ~60 FPS
		MaxIterations: 1000,
		Timeout:       time.Second * 30,
		EnableLogging: true,
		LogLevel:      "INFO",
	}
}

// ExecutionStatistics 执行统计信息
type ExecutionStatistics struct {
	TotalTicks         int64
	SuccessfulTicks    int64
	FailedTicks        int64
	RunningTicks       int64
	StartTime          time.Time
	LastTickTime       time.Time
	AverageTickTime    time.Duration
	TotalExecutionTime time.Duration
	mutex              sync.RWMutex
}

// NewExecutionStatistics 创建执行统计
func NewExecutionStatistics() *ExecutionStatistics {
	return &ExecutionStatistics{
		StartTime: time.Now(),
	}
}

// RecordTick 记录一次执行
func (es *ExecutionStatistics) RecordTick(status NodeStatus, duration time.Duration) {
	es.mutex.Lock()
	defer es.mutex.Unlock()

	es.TotalTicks++
	es.LastTickTime = time.Now()
	es.TotalExecutionTime += duration

	switch status {
	case Success:
		es.SuccessfulTicks++
	case Failure:
		es.FailedTicks++
	case Running:
		es.RunningTicks++
	}

	if es.TotalTicks > 0 {
		es.AverageTickTime = es.TotalExecutionTime / time.Duration(es.TotalTicks)
	}
}

// GetStatistics 获取统计信息
func (es *ExecutionStatistics) GetStatistics() map[string]interface{} {
	es.mutex.RLock()
	defer es.mutex.RUnlock()

	return map[string]interface{}{
		"total_ticks":          es.TotalTicks,
		"successful_ticks":     es.SuccessfulTicks,
		"failed_ticks":         es.FailedTicks,
		"running_ticks":        es.RunningTicks,
		"success_rate":         float64(es.SuccessfulTicks) / float64(es.TotalTicks),
		"failure_rate":         float64(es.FailedTicks) / float64(es.TotalTicks),
		"average_tick_time":    es.AverageTickTime.Milliseconds(),
		"total_runtime":        time.Since(es.StartTime).Seconds(),
		"total_execution_time": es.TotalExecutionTime.Milliseconds(),
	}
}

// BehaviorTreeEngine 行为树执行引擎
type BehaviorTreeEngine struct {
	tree        *BehaviorTree
	config      *ExecutionConfig
	statistics  *ExecutionStatistics
	isRunning   bool
	isPaused    bool
	stopChannel chan bool
	mutex       sync.RWMutex

	// 事件回调
	onTick   func(status NodeStatus, duration time.Duration)
	onStart  func()
	onStop   func()
	onPause  func()
	onResume func()
	onError  func(error)
}

// NewBehaviorTreeEngine 创建行为树执行引擎
func NewBehaviorTreeEngine(tree *BehaviorTree, config *ExecutionConfig) *BehaviorTreeEngine {
	if config == nil {
		config = DefaultExecutionConfig()
	}

	return &BehaviorTreeEngine{
		tree:        tree,
		config:      config,
		statistics:  NewExecutionStatistics(),
		stopChannel: make(chan bool, 1),
	}
}

// SetCallbacks 设置回调函数
func (engine *BehaviorTreeEngine) SetCallbacks(
	onTick func(NodeStatus, time.Duration),
	onStart, onStop, onPause, onResume func(),
	onError func(error),
) {
	engine.onTick = onTick
	engine.onStart = onStart
	engine.onStop = onStop
	engine.onPause = onPause
	engine.onResume = onResume
	engine.onError = onError
}

// Start 启动执行引擎
func (engine *BehaviorTreeEngine) Start() error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()

	if engine.isRunning {
		return fmt.Errorf("engine is already running")
	}

	if engine.tree == nil || engine.tree.Root == nil {
		return fmt.Errorf("behavior tree or root node is nil")
	}

	engine.isRunning = true
	engine.isPaused = false

	if engine.onStart != nil {
		engine.onStart()
	}

	go engine.executionLoop()

	return nil
}

// Stop 停止执行引擎
func (engine *BehaviorTreeEngine) Stop() {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()

	if !engine.isRunning {
		return
	}

	engine.isRunning = false
	engine.stopChannel <- true

	if engine.onStop != nil {
		engine.onStop()
	}
}

// Pause 暂停执行
func (engine *BehaviorTreeEngine) Pause() {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()

	if !engine.isRunning || engine.isPaused {
		return
	}

	engine.isPaused = true

	if engine.onPause != nil {
		engine.onPause()
	}
}

// Resume 恢复执行
func (engine *BehaviorTreeEngine) Resume() {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()

	if !engine.isRunning || !engine.isPaused {
		return
	}

	engine.isPaused = false

	if engine.onResume != nil {
		engine.onResume()
	}
}

// IsRunning 检查是否正在运行
func (engine *BehaviorTreeEngine) IsRunning() bool {
	engine.mutex.RLock()
	defer engine.mutex.RUnlock()
	return engine.isRunning
}

// IsPaused 检查是否暂停
func (engine *BehaviorTreeEngine) IsPaused() bool {
	engine.mutex.RLock()
	defer engine.mutex.RUnlock()
	return engine.isPaused
}

// TickOnce 执行一次Tick
func (engine *BehaviorTreeEngine) TickOnce() (NodeStatus, error) {
	engine.mutex.RLock()
	defer engine.mutex.RUnlock()

	if engine.tree == nil || engine.tree.Root == nil {
		return Invalid, fmt.Errorf("behavior tree or root node is nil")
	}

	startTime := time.Now()
	status := engine.tree.Tick()
	duration := time.Since(startTime)

	engine.statistics.RecordTick(status, duration)

	if engine.onTick != nil {
		engine.onTick(status, duration)
	}

	if engine.config.EnableLogging {
		engine.logTick(status, duration)
	}

	return status, nil
}

// executionLoop 执行循环
func (engine *BehaviorTreeEngine) executionLoop() {
	defer func() {
		if r := recover(); r != nil {
			if engine.onError != nil {
				engine.onError(fmt.Errorf("execution loop panic: %v", r))
			}
		}
	}()

	ticker := time.NewTicker(engine.config.TickInterval)
	defer ticker.Stop()

	timeoutTimer := time.NewTimer(engine.config.Timeout)
	defer timeoutTimer.Stop()

	iterationCount := 0

	for {
		select {
		case <-engine.stopChannel:
			return
		case <-timeoutTimer.C:
			if engine.onError != nil {
				engine.onError(fmt.Errorf("execution timeout after %v", engine.config.Timeout))
			}
			return
		case <-ticker.C:
			if engine.isPaused {
				continue
			}

			// 检查最大迭代次数
			if engine.config.MaxIterations > 0 && iterationCount >= engine.config.MaxIterations {
				if engine.onError != nil {
					engine.onError(fmt.Errorf("reached maximum iterations: %d", engine.config.MaxIterations))
				}
				return
			}

			status, err := engine.TickOnce()
			if err != nil {
				if engine.onError != nil {
					engine.onError(err)
				}
				continue
			}

			iterationCount++

			// 根据执行模式决定是否继续
			switch engine.config.Mode {
			case SingleStep:
				return
			case Continuous:
				// 如果树执行完成（Success或Failure），可以选择重置或停止
				if status == Success || status == Failure {
					engine.tree.Reset() // 重置树以便下次执行
				}
			case TimeBased:
				// 基于时间的执行，继续运行
			}
		}
	}
}

// logTick 记录Tick日志
func (engine *BehaviorTreeEngine) logTick(status NodeStatus, duration time.Duration) {
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	fmt.Printf("[%s] [%s] Tick completed: Status=%s, Duration=%v, Total Ticks=%d\n",
		timestamp, engine.config.LogLevel, status.String(), duration, engine.statistics.TotalTicks)
}

// GetStatistics 获取执行统计信息
func (engine *BehaviorTreeEngine) GetStatistics() map[string]interface{} {
	return engine.statistics.GetStatistics()
}

// GetConfig 获取执行配置
func (engine *BehaviorTreeEngine) GetConfig() *ExecutionConfig {
	return engine.config
}

// UpdateConfig 更新执行配置
func (engine *BehaviorTreeEngine) UpdateConfig(config *ExecutionConfig) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()

	if engine.isRunning {
		return fmt.Errorf("cannot update config while engine is running")
	}

	engine.config = config
	return nil
}

// BehaviorTreeManager 行为树管理器 - 管理多个行为树
type BehaviorTreeManager struct {
	trees   map[string]*BehaviorTreeEngine
	mutex   sync.RWMutex
	context context.Context
	cancel  context.CancelFunc
}

// NewBehaviorTreeManager 创建行为树管理器
func NewBehaviorTreeManager() *BehaviorTreeManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &BehaviorTreeManager{
		trees:   make(map[string]*BehaviorTreeEngine),
		context: ctx,
		cancel:  cancel,
	}
}

// AddTree 添加行为树
func (manager *BehaviorTreeManager) AddTree(name string, engine *BehaviorTreeEngine) error {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()

	if _, exists := manager.trees[name]; exists {
		return fmt.Errorf("tree with name '%s' already exists", name)
	}

	manager.trees[name] = engine
	return nil
}

// RemoveTree 移除行为树
func (manager *BehaviorTreeManager) RemoveTree(name string) error {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()

	engine, exists := manager.trees[name]
	if !exists {
		return fmt.Errorf("tree with name '%s' not found", name)
	}

	engine.Stop()
	delete(manager.trees, name)
	return nil
}

// GetTree 获取行为树引擎
func (manager *BehaviorTreeManager) GetTree(name string) (*BehaviorTreeEngine, error) {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()

	engine, exists := manager.trees[name]
	if !exists {
		return nil, fmt.Errorf("tree with name '%s' not found", name)
	}

	return engine, nil
}

// StartAll 启动所有行为树
func (manager *BehaviorTreeManager) StartAll() error {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()

	for name, engine := range manager.trees {
		if err := engine.Start(); err != nil {
			return fmt.Errorf("failed to start tree '%s': %v", name, err)
		}
	}

	return nil
}

// StopAll 停止所有行为树
func (manager *BehaviorTreeManager) StopAll() {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()

	for _, engine := range manager.trees {
		engine.Stop()
	}
}

// GetAllStatistics 获取所有行为树的统计信息
func (manager *BehaviorTreeManager) GetAllStatistics() map[string]map[string]interface{} {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()

	result := make(map[string]map[string]interface{})
	for name, engine := range manager.trees {
		result[name] = engine.GetStatistics()
	}

	return result
}

// ListTrees 列出所有行为树名称
func (manager *BehaviorTreeManager) ListTrees() []string {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()

	names := make([]string, 0, len(manager.trees))
	for name := range manager.trees {
		names = append(names, name)
	}

	return names
}

// Shutdown 关闭管理器
func (manager *BehaviorTreeManager) Shutdown() {
	manager.StopAll()
	manager.cancel()
}

// DebugNode 用于调试的节点包装器
type DebugNode struct {
	Node
	name              string
	debugInfo         map[string]interface{}
	onExecute         func(node Node, status NodeStatus)
	executionCount    int
	lastStatus        NodeStatus
	lastExecutionTime time.Time
}

// NewDebugNode 创建调试节点包装器
func NewDebugNode(node Node, name string) *DebugNode {
	return &DebugNode{
		Node:      node,
		name:      name,
		debugInfo: make(map[string]interface{}),
	}
}

// Execute 执行节点并记录调试信息
func (d *DebugNode) Execute(ctx *ExecutionContext) NodeStatus {
	startTime := time.Now()
	status := d.Node.Execute(ctx)
	executionTime := time.Since(startTime)

	d.executionCount++
	d.lastStatus = status
	d.lastExecutionTime = startTime

	// 记录调试信息
	d.debugInfo["execution_count"] = d.executionCount
	d.debugInfo["last_status"] = status.String()
	d.debugInfo["last_execution_time"] = executionTime.Milliseconds()
	d.debugInfo["last_timestamp"] = startTime.Format(time.RFC3339)

	// 将调试信息写入黑板
	ctx.BlackBoard.Set(fmt.Sprintf("debug_%s", d.name), d.debugInfo)

	if d.onExecute != nil {
		d.onExecute(d.Node, status)
	}

	return status
}

// SetExecuteCallback 设置执行回调
func (d *DebugNode) SetExecuteCallback(callback func(node Node, status NodeStatus)) {
	d.onExecute = callback
}

// GetDebugInfo 获取调试信息
func (d *DebugNode) GetDebugInfo() map[string]interface{} {
	return d.debugInfo
}
