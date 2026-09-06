package dag

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/rs/zerolog"
)

// NodeStatus 节点状态
type NodeStatus string

const (
	NodeStatusPending  NodeStatus = "pending"  // 等待执行
	NodeStatusRunning  NodeStatus = "running"  // 执行中
	NodeStatusSuccess  NodeStatus = "success"  // 执行成功
	NodeStatusFailed   NodeStatus = "failed"   // 执行失败
	NodeStatusSkipped  NodeStatus = "skipped"  // 跳过执行（条件不满足或手动跳过）
	NodeStatusCanceled NodeStatus = "canceled" // 被取消
)

// String 实现 fmt.Stringer，便于日志与与字符串字面量比较（when 表达式等）。
func (s NodeStatus) String() string {
	return string(s)
}

// DAGStatus DAG整体状态
type DAGStatus string

const (
	DAGStatusNotStarted DAGStatus = "not_started" // 未开始（所有节点都是pending）
	DAGStatusRunning    DAGStatus = "running"     // 执行中（有节点在运行）
	DAGStatusSuccess    DAGStatus = "success"     // 成功完成（所有节点都成功）
	DAGStatusFailed     DAGStatus = "failed"      // 失败完成（有节点失败）
	DAGStatusCanceled   DAGStatus = "canceled"    // 取消完成（有节点取消，无失败）
	DAGStatusPartial    DAGStatus = "partial"     // 部分完成（有完成有未完成）
)

// IsCompleted 判断节点是否已完成（成功、失败、跳过、取消都算完成）
func (s NodeStatus) IsCompleted() bool {
	return s == NodeStatusSuccess || s == NodeStatusFailed || s == NodeStatusSkipped || s == NodeStatusCanceled
}

// IsSuccess 判断节点是否成功完成
func (s NodeStatus) IsSuccess() bool {
	return s == NodeStatusSuccess || s == NodeStatusSkipped
}

// IsFinal 判断是否为最终状态（不会再变化）
func (s NodeStatus) IsFinal() bool {
	return s.IsCompleted()
}

// NewDAG 创建新的DAG
func NewDAG() *DAG {
	return &DAG{
		Nodes:  make(map[string]DAGNoder),
		Edges:  make(map[string][]string),
		Strict: true,
	}
}

// DAGNoder 节点接口（由业务层实现）
// 完整的节点抽象，包含名称、依赖关系和运行时状态
type DAGNoder interface {
	// NodeName 获取节点名称
	NodeName() string
	// DependsNodes 获取节点依赖的任务名称列表
	DependsNodes() []string
	// GetStatus 获取节点状态
	GetStatus() NodeStatus
	// SetStatus 设置节点状态
	SetStatus(NodeStatus)
	// IsCompleted 判断节点是否已完成
	IsCompleted() bool
	// IsSuccess 判断节点是否成功完成
	IsSuccess() bool
	// When 获取节点的执行条件表达式
	// 返回空字符串表示无条件限制（等同于 "always"）
	When() string
	// Enabled 节点是否启用；false 时跳过执行（等同 when 不匹配）。
	Enabled() bool
}

// DAGNode DAG节点（带状态）
type DAGNode struct {
	Name         string     `json:"name" description:"名称"`
	Dependencies []string   `json:"dependencies"` // 依赖的节点名称列表
	Status       NodeStatus `json:"status" description:"状态"`
	Data         any        `json:"data,omitempty"` // 业务数据（可选，用于存储额外信息）
	// Disabled 为 true 时跳过执行（Enabled 返回 false）。
	Disabled bool `json:"disabled,omitempty" description:"Disabled 为 true 时跳过执行（Enabled 返回 false）"`

	// WhenCondition 执行条件表达式，用于动态控制节点是否执行
	//
	// 支持的格式:
	//   - 内置条件: "always"（始终执行）, "never"（永不执行）, "on_success"（依赖成功时执行）, "on_failure"（依赖失败时执行）
	//   - 自定义表达式: "params.env == 'prod'"（基于参数）, "deps.build.status == 'success'"（基于依赖状态）
	//   - 复杂表达式: "params.env in ['staging', 'prod'] && params.branch == 'main'"
	//
	// 默认值: 空字符串等同于 "always"
	//
	// 可用变量:
	//   - params: 用户提供的参数（map[string]interface{}）
	//   - deps: 依赖节点信息（map[string]*DepNodeInfo），包含 status 字段
	//   - vars: 自定义变量（map[string]interface{}）
	//
	// 错误处理: 表达式评估错误时默认执行节点（fail-safe 原则）
	//
	// 示例:
	//   WhenCondition: "always"                                    // 始终执行
	//   WhenCondition: "params.env == 'prod'"                      // 生产环境执行
	//   WhenCondition: "on_failure"                                // 依赖失败时执行（用于清理）
	//   WhenCondition: "deps.build.status == 'success' && params.deploy"  // 组合条件
	//
	// 注意:
	//   1. 需要通过 DAG.WithEvaluator() 设置评估器才能启用 when 条件功能
	//   2. 未设置评估器时，所有 when 条件被忽略（向后兼容）
	//   3. 建议表达式长度 < 200 字符，避免过于复杂
	//   4. 避免在 when 条件中使用敏感信息（如密码、密钥）
	WhenCondition string `json:"when,omitempty" description:"WhenCondition 执行条件表达式，用于动态控制节点是否执行 支持的格式: - 内置条件: \"always\"（始终执行）, \"never\"（永不执行）, \"on_success\"（依赖成功时执行）, \"on_fa..."`
}

// NodeName 实现 DAGNoder 接口
func (n *DAGNode) NodeName() string {
	return n.Name
}

// DependsNodes 实现 DAGNoder 接口
func (n *DAGNode) DependsNodes() []string {
	return n.Dependencies
}

// GetStatus 实现 DAGNoder 接口
func (n *DAGNode) GetStatus() NodeStatus {
	return n.Status
}

// SetStatus 实现 DAGNoder 接口
func (n *DAGNode) SetStatus(status NodeStatus) {
	n.Status = status
}

// IsCompleted 实现 DAGNoder 接口
func (n *DAGNode) IsCompleted() bool {
	return n.Status.IsCompleted()
}

// IsSuccess 实现 DAGNoder 接口
func (n *DAGNode) IsSuccess() bool {
	return n.Status.IsSuccess()
}

// When 实现 DAGNoder 接口
func (n *DAGNode) When() string {
	if n.WhenCondition == "" {
		return "always" // 默认值，保证向后兼容
	}
	return n.WhenCondition
}

// Enabled 实现 DAGNoder 接口
func (n *DAGNode) Enabled() bool {
	return n != nil && !n.Disabled
}

// DAG 表示有向无环图
type DAG struct {
	Nodes  map[string]DAGNoder `json:"-"`      // 节点映射（接口类型，不直接序列化）
	Edges  map[string][]string `json:"edges"`  // 邻接表：node -> 它依赖的节点列表
	Strict bool                `json:"strict" description:"是否严格模式"` // 是否启用严格依赖校验

	// evaluator when 条件评估器
	evaluator *WhenEvaluator `json:"-"`
	// 日志（不序列化）
	log *zerolog.Logger `json:"-"`
}

func (d *DAG) WithLogger(log *zerolog.Logger) *DAG {
	d.log = log
	return d
}

// WithStrict 设置是否启用严格依赖校验
func (d *DAG) WithStrict(strict bool) *DAG {
	d.Strict = strict
	return d
}

// WithEvaluator 设置 when 评估器
func (d *DAG) WithEvaluator(evaluator *WhenEvaluator) *DAG {
	d.evaluator = evaluator
	return d
}

func (d *DAG) Debug(format string, v ...any) {
	if d.log == nil {
		return
	}
	d.log.Debug().Msgf(format, v...)
}

// AddNode 添加节点
func (d *DAG) AddNode(nodes ...DAGNoder) error {
	for _, node := range nodes {
		if node == nil {
			return fmt.Errorf("node is nil")
		}
		name := strings.TrimSpace(node.NodeName())
		if name == "" {
			return fmt.Errorf("node name is empty")
		}
		if _, exists := d.Nodes[name]; exists {
			return fmt.Errorf("node %s already exists", name)
		}
		// 如果节点状态未初始化（空字符串），设置为Pending
		if node.GetStatus() == "" {
			node.SetStatus(NodeStatusPending)
		}
		d.Nodes[name] = node
	}
	return nil
}

// BuildEdges 构建边关系，并检测循环依赖
// 返回 error 如果检测到循环依赖
func (d *DAG) BuildEdges() error {
	// 清空现有的边
	d.Edges = make(map[string][]string)

	for _, node := range d.Nodes {
		// 为每个节点初始化边列表
		d.Edges[node.NodeName()] = []string{}

		// 添加依赖关系
		for _, dep := range node.DependsNodes() {
			if _, exists := d.Nodes[dep]; exists {
				d.Edges[node.NodeName()] = append(d.Edges[node.NodeName()], dep)
			}
		}
	}

	// 检测循环依赖
	if err := d.detectCycle(); err != nil {
		return err
	}

	return nil
}

// detectCycle 使用 DFS 检测循环依赖
func (d *DAG) detectCycle() error {
	// 三色标记法：white(0) -> gray(1) -> black(2)
	color := make(map[string]int)
	for name := range d.Nodes {
		color[name] = 0 // white: 未访问
	}

	var dfs func(string, []string) error
	dfs = func(node string, path []string) error {
		if color[node] == 1 {
			// gray: 正在访问中，发现回边（循环）
			cycle := append(path, node)
			return fmt.Errorf("circular dependency detected: %s", strings.Join(cycle, " -> "))
		}
		if color[node] == 2 {
			// black: 已完成访问
			return nil
		}

		color[node] = 1 // 标记为 gray（访问中）
		path = append(path, node)

		// 访问所有依赖节点
		for _, dep := range d.Edges[node] {
			if err := dfs(dep, path); err != nil {
				return err
			}
		}

		color[node] = 2 // 标记为 black（已完成）
		return nil
	}

	// 对所有节点执行 DFS
	for name := range d.Nodes {
		if color[name] == 0 {
			if err := dfs(name, []string{}); err != nil {
				return err
			}
		}
	}

	return nil
}

// dagSnapshot 用于序列化的临时结构
type dagSnapshot struct {
	Nodes  []*DAGNode          `json:"nodes"`
	Edges  map[string][]string `json:"edges"`
	Strict bool                `json:"strict" description:"是否严格模式"`
}

// Save 序列化DAG为JSON（用于存储到数据库）
func (d *DAG) Save() ([]byte, error) {
	// 确保边已构建
	if len(d.Edges) == 0 {
		if err := d.BuildEdges(); err != nil {
			return nil, fmt.Errorf("failed to build edges: %w", err)
		}
	}

	// 创建快照：提取每个节点的基本信息和状态
	snapshot := dagSnapshot{
		Nodes:  make([]*DAGNode, 0, len(d.Nodes)),
		Edges:  d.Edges,
		Strict: d.Strict,
	}

	for _, node := range d.Nodes {
		snap := &DAGNode{
			Name:         node.NodeName(),
			Dependencies: append([]string(nil), node.DependsNodes()...),
			Status:       node.GetStatus(),
			// Data 不序列化，业务数据由业务层自己管理
		}
		if n, ok := node.(*DAGNode); ok {
			snap.WhenCondition = n.WhenCondition
			snap.Disabled = n.Disabled
		} else {
			snap.Disabled = !node.Enabled()
			if w := node.When(); w != "" && w != "always" {
				snap.WhenCondition = w
			}
		}
		snapshot.Nodes = append(snapshot.Nodes, snap)
	}

	return json.Marshal(snapshot)
}

// Load 从JSON数据恢复DAG
func (d *DAG) Load(data []byte) error {
	var snapshot dagSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return fmt.Errorf("failed to unmarshal DAG: %w", err)
	}

	// 恢复节点（创建DAGNode实例）
	d.Nodes = make(map[string]DAGNoder, len(snapshot.Nodes))
	for _, node := range snapshot.Nodes {
		d.Nodes[node.Name] = node
	}

	// 恢复边和配置
	d.Edges = snapshot.Edges
	d.Strict = snapshot.Strict

	// 如果边未被序列化或为空，重新构建
	if len(d.Edges) == 0 {
		if err := d.BuildEdges(); err != nil {
			return fmt.Errorf("failed to build edges: %w", err)
		}
	}
	return nil
}

// LoadFromJSON 静态方法：从JSON创建新的DAG实例
func LoadFromJSON(data []byte) (*DAG, error) {
	dag := NewDAG()
	if err := dag.Load(data); err != nil {
		return nil, err
	}
	return dag, nil
}

// UpdateNodeStatus 更新节点状态
func (d *DAG) UpdateNodeStatus(nodeName string, status NodeStatus) error {
	node, exists := d.Nodes[nodeName]
	if !exists {
		return fmt.Errorf("node %s not found", nodeName)
	}
	node.SetStatus(status)
	return nil
}

// GetNodeStatus 获取节点状态
func (d *DAG) GetNodeStatus(nodeName string) (NodeStatus, error) {
	node, exists := d.Nodes[nodeName]
	if !exists {
		return "", fmt.Errorf("node %s not found", nodeName)
	}
	return node.GetStatus(), nil
}

// GetNode 获取节点
func (d *DAG) GetNode(nodeName string) DAGNoder {
	return d.Nodes[nodeName]
}

// GetNextRunnableTasks 获取下一批可运行的任务
// 返回所有依赖都已成功完成(Success/Skipped)且当前状态为Pending的任务
// ctx 参数为可选的评估上下文，用于 when 条件评估
func (d *DAG) GetNextRunnableTasks(ctx *EvalContext) []DAGNoder {
	if len(d.Edges) == 0 {
		if err := d.BuildEdges(); err != nil {
			// 循环依赖错误时返回空列表
			d.Debug("failed to build edges: %v", err)
			return []DAGNoder{}
		}
	}

	runnable := make([]DAGNoder, 0)

	// 按拓扑顺序遍历节点，确保依赖节点总是在被依赖节点之前被处理
	// 这样当某个节点被标记为 skipped 时，其下游节点能在同一次遍历中正确评估
	orderedNodes := d.getTopologicalOrder()

	for _, node := range orderedNodes {
		// 只考虑Pending状态的节点
		if node.GetStatus() != NodeStatusPending {
			continue
		}

		// 检查所有依赖是否都处于最终状态（成功、失败、跳过）
		allDepsFinal := true
		allDepsSuccess := true
		hasFailedDeps := false

		for _, depName := range node.DependsNodes() {
			depNode, exists := d.Nodes[depName]
			if !exists {
				// 依赖不存在，跳过此节点
				allDepsFinal = false
				allDepsSuccess = false
				break
			}

			status := depNode.GetStatus()
			// 依赖必须是最终状态
			if !status.IsCompleted() {
				allDepsFinal = false
				allDepsSuccess = false
				break
			}

			// 检查是否成功
			if !depNode.IsSuccess() {
				allDepsSuccess = false
				if status == NodeStatusFailed {
					hasFailedDeps = true
				}
			}
		}

		// 如果不是所有依赖都已完成，跳过此节点
		if !allDepsFinal {
			continue
		}

		// 获取节点的 when 条件
		whenCond := node.When()
		if whenCond == "" {
			whenCond = "always"
		}

		// 特殊处理：on_failure 需要在有依赖失败时才考虑运行
		// 其他情况需要所有依赖成功
		canEvaluate := false
		if whenCond == "on_failure" {
			// on_failure: 至少有一个依赖失败时才考虑运行
			canEvaluate = hasFailedDeps
		} else {
			// 其他条件: 所有依赖成功时才考虑运行
			canEvaluate = allDepsSuccess
		}

		if canEvaluate {
			if !node.Enabled() {
				node.SetStatus(NodeStatusSkipped)
				d.Debug("Node '%s': skipped due to disabled", node.NodeName())
				continue
			}
			// 评估 when 条件
			shouldRun, err := d.evaluateWhen(node, ctx)
			if err != nil {
				// 表达式错误时记录日志，默认执行（失败安全原则）
				d.Debug("Node '%s': failed to evaluate when condition '%s': %v, default to run",
					node.NodeName(), node.When(), err)
				shouldRun = true
			}

			// 根据条件决定操作
			if shouldRun {
				runnable = append(runnable, node)
			} else {
				// 条件不满足，标记为 skipped
				node.SetStatus(NodeStatusSkipped)
				d.Debug("Node '%s': skipped due to when condition '%s' evaluated to false",
					node.NodeName(), node.When())
			}
		} else if !allDepsSuccess && d.evaluator != nil {
			// 只有当设置了 evaluator 时，才自动将依赖失败的节点标记为 skipped
			// 向后兼容：没有 evaluator 时保持 Pending 状态
			node.SetStatus(NodeStatusSkipped)
			d.Debug("node %s skipped due to failed dependencies", node.NodeName())
		}
	}

	// 按名称排序，保证稳定输出
	slices.SortFunc(runnable, func(a, b DAGNoder) int {
		return strings.Compare(a.NodeName(), b.NodeName())
	})

	return runnable
}

// getTopologicalOrder 返回节点的拓扑排序顺序
// 使用 Kahn 算法进行拓扑排序，确保依赖节点总是在被依赖节点之前
func (d *DAG) getTopologicalOrder() []DAGNoder {
	// 计算每个节点的入度（有多少个节点依赖它）
	inDegree := make(map[string]int)
	for name := range d.Nodes {
		inDegree[name] = 0
	}
	// 遍历所有节点的依赖列表，累加被依赖节点的入度
	for _, node := range d.Nodes {
		for range node.DependsNodes() {
			// node 依赖 dep，所以 node 的入度应该增加
			inDegree[node.NodeName()]++
		}
	}

	// 将入度为 0 的节点加入队列（按名称排序保证稳定性）
	queue := make([]string, 0)
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}
	slices.Sort(queue) // 保证稳定的输出顺序

	// Kahn 算法：逐个移除入度为 0 的节点
	result := make([]DAGNoder, 0, len(d.Nodes))
	for len(queue) > 0 {
		// 取出队首节点
		nodeName := queue[0]
		queue = queue[1:]

		node := d.Nodes[nodeName]
		result = append(result, node)

		// 找出所有依赖当前节点的节点，将它们的入度减 1
		for _, candidate := range d.Nodes {
			for _, dep := range candidate.DependsNodes() {
				if dep == nodeName {
					inDegree[candidate.NodeName()]--
					if inDegree[candidate.NodeName()] == 0 {
						// 入度变为 0，加入队列
						queue = append(queue, candidate.NodeName())
						// 保持队列有序
						slices.Sort(queue)
					}
				}
			}
		}
	}

	// 如果还有节点未被处理，说明存在环或孤立节点，将它们按名称排序后追加
	// 注意：这种情况理论上不应该发生，因为 BuildEdges 会检测环
	if len(result) < len(d.Nodes) {
		remaining := make([]string, 0)
		for name := range d.Nodes {
			found := false
			for _, node := range result {
				if node.NodeName() == name {
					found = true
					break
				}
			}
			if !found {
				remaining = append(remaining, name)
			}
		}
		slices.Sort(remaining)
		for _, name := range remaining {
			result = append(result, d.Nodes[name])
		}
	}

	return result
}

// evaluateWhen 评估节点的 when 条件。
// 每次只注入「当前节点」的直接依赖，避免共用 EvalContext 时兄弟分支 deps 污染 on_success/on_failure。
func (d *DAG) evaluateWhen(node DAGNoder, ctx *EvalContext) (bool, error) {
	// 如果未设置评估器，默认返回 true（向后兼容）
	if d.evaluator == nil {
		return true, nil
	}

	when := node.When()
	if when == "" {
		when = "always"
	}

	evalCtx := &EvalContext{
		Params: map[string]any{},
		Deps:   map[string]*DepNodeInfo{},
		Vars:   map[string]any{},
	}
	if ctx != nil {
		if ctx.Params != nil {
			evalCtx.Params = ctx.Params
		}
		if ctx.Vars != nil {
			evalCtx.Vars = ctx.Vars
		}
	}

	for _, depName := range node.DependsNodes() {
		depNode, exists := d.Nodes[depName]
		if !exists {
			continue
		}
		info := &DepNodeInfo{Status: depNode.GetStatus()}
		// 保留业务层预先填入的 Result（若有）
		if ctx != nil && ctx.Deps != nil {
			if existing, ok := ctx.Deps[depName]; ok && existing != nil {
				info.Result = existing.Result
			}
		}
		evalCtx.Deps[depName] = info
	}

	return d.evaluator.Evaluate(when, evalCtx)
}

// ResetAllStatus 重置所有节点状态为Pending
func (d *DAG) ResetAllStatus() {
	for _, node := range d.Nodes {
		node.SetStatus(NodeStatusPending)
	}
}

// GetNodesByStatus 获取指定状态的所有节点
func (d *DAG) GetNodesByStatus(status NodeStatus) []DAGNoder {
	nodes := make([]DAGNoder, 0)
	for _, node := range d.Nodes {
		if node.GetStatus() == status {
			nodes = append(nodes, node)
		}
	}
	// 按名称排序
	slices.SortFunc(nodes, func(a, b DAGNoder) int {
		return strings.Compare(a.NodeName(), b.NodeName())
	})
	return nodes
}

// ValidateAllWhenConditions 验证所有节点的 when 条件表达式
//
// 在 DAG 构建时调用此方法可以提前发现表达式语法错误，避免运行时错误。
//
// 返回:
//   - []error: 所有验证错误的列表，如果无错误则返回 nil 或空切片
//
// 示例:
//
//	dag.AddNode(...)
//	if errs := dag.ValidateAllWhenConditions(); len(errs) > 0 {
//	    for _, err := range errs {
//	        log.Error(err)
//	    }
//	    return fmt.Errorf("invalid when conditions found")
//	}
func (d *DAG) ValidateAllWhenConditions() []error {
	// 如果没有设置 evaluator，所有 when 条件都会被忽略，无需验证
	if d.evaluator == nil {
		return nil
	}

	var errors []error
	for _, node := range d.Nodes {
		when := node.When()
		if when == "" {
			continue // 空条件等同于 "always"，无需验证
		}

		if err := d.evaluator.ValidateExpression(when); err != nil {
			errors = append(errors, fmt.Errorf(
				"Node '%s': invalid when condition '%s': %w",
				node.NodeName(), when, err,
			))
		}
	}

	return errors
}

// IsCompleted 判断整个 DAG 是否已完成
// 当所有节点都处于完成状态（success/failed/skipped/canceled）时返回 true
func (d *DAG) IsCompleted() bool {
	if len(d.Nodes) == 0 {
		return true // 空 DAG 视为已完成
	}

	for _, node := range d.Nodes {
		if !node.IsCompleted() {
			return false
		}
	}
	return true
}

// IsSuccess 判断整个 DAG 是否成功完成
// 当所有节点都成功完成（success/skipped）时返回 true
// 这意味着整个流程正常执行完成，没有失败或被取消的任务
func (d *DAG) IsSuccess() bool {
	if len(d.Nodes) == 0 {
		return true // 空 DAG 视为成功
	}

	for _, node := range d.Nodes {
		if !node.IsSuccess() {
			return false
		}
	}
	return true
}

// IsFailed 判断整个 DAG 是否失败完成(最终状态)
// 当所有节点都已完成且至少有一个节点失败(failed)时返回 true
// 注意:这是最终状态,不是中间状态。如果还有节点在运行,返回 false
func (d *DAG) IsFailed() bool {
	if len(d.Nodes) == 0 {
		return false // 空 DAG 不算失败
	}

	// 首先检查是否所有节点都已完成
	for _, node := range d.Nodes {
		if !node.IsCompleted() {
			return false // 还有未完成的节点,不是最终失败状态
		}
	}

	// 所有节点都已完成,检查是否有失败的
	for _, node := range d.Nodes {
		if node.GetStatus() == NodeStatusFailed {
			return true
		}
	}
	return false
}

// IsCanceled 判断整个 DAG 是否被取消完成(最终状态)
// 当所有节点都已完成且至少有一个节点被取消(canceled)且没有失败节点时返回 true
// 注意:这是最终状态,不是中间状态。失败优先于取消
func (d *DAG) IsCanceled() bool {
	if len(d.Nodes) == 0 {
		return false // 空 DAG 不算取消
	}

	// 首先检查是否所有节点都已完成
	for _, node := range d.Nodes {
		if !node.IsCompleted() {
			return false // 还有未完成的节点,不是最终取消状态
		}
	}

	// 检查是否有失败的节点(失败优先于取消)
	for _, node := range d.Nodes {
		if node.GetStatus() == NodeStatusFailed {
			return false // 有失败节点,不算取消
		}
	}

	// 所有节点都已完成且没有失败,检查是否有被取消的
	for _, node := range d.Nodes {
		if node.GetStatus() == NodeStatusCanceled {
			return true
		}
	}
	return false
}

// GetDAGStatus 获取 DAG 的整体状态
// 返回值说明:
// - DAGStatusNotStarted: 未开始（所有节点都是 pending）
// - DAGStatusRunning: 执行中（有节点正在运行）
// - DAGStatusSuccess: 成功完成（所有节点都成功）
// - DAGStatusFailed: 失败完成（所有节点完成且有失败）
// - DAGStatusCanceled: 取消完成（所有节点完成且有取消，无失败）
// - DAGStatusPartial: 部分完成（有待执行的节点）
//
// 注意:如果有节点失败但还有节点在运行,返回 DAGStatusRunning 而不是 DAGStatusFailed
func (d *DAG) GetDAGStatus() DAGStatus {
	if len(d.Nodes) == 0 {
		return DAGStatusSuccess // 空 DAG 视为成功
	}

	// 统计各种状态
	hasRunning := false
	hasPending := false
	hasFailed := false
	hasCanceled := false
	allCompleted := true

	for _, node := range d.Nodes {
		status := node.GetStatus()
		switch status {
		case NodeStatusRunning:
			hasRunning = true
			allCompleted = false
		case NodeStatusPending:
			hasPending = true
			allCompleted = false
		case NodeStatusFailed:
			hasFailed = true
		case NodeStatusCanceled:
			hasCanceled = true
		}
	}

	// 如果有节点在运行,DAG 处于运行状态(即使有节点已经失败)
	if hasRunning {
		return DAGStatusRunning
	}

	// 如果有待执行的节点
	if hasPending {
		// 检查是否所有节点都是 pending（未开始）
		allPending := true
		for _, node := range d.Nodes {
			if node.GetStatus() != NodeStatusPending {
				allPending = false
				break
			}
		}
		if allPending {
			return DAGStatusNotStarted
		}
		// 有些节点已完成，有些还在等待
		return DAGStatusPartial
	}

	// 所有节点都已完成,判断最终状态
	if allCompleted {
		// 优先返回失败状态
		if hasFailed {
			return DAGStatusFailed
		}
		// 其次返回取消状态
		if hasCanceled {
			return DAGStatusCanceled
		}
		// 都没有失败或取消,说明全部成功
		return DAGStatusSuccess
	}

	// 默认返回部分完成
	return DAGStatusPartial
}

// IsRunning 判断 DAG 是否正在执行中
// 只要有一个节点处于 running 状态就返回 true
func (d *DAG) IsRunning() bool {
	for _, node := range d.Nodes {
		if node.GetStatus() == NodeStatusRunning {
			return true
		}
	}
	return false
}

// HasStarted 判断 DAG 是否已开始执行
// 只要有节点不是 pending 状态就返回 true
func (d *DAG) HasStarted() bool {
	for _, node := range d.Nodes {
		if node.GetStatus() != NodeStatusPending {
			return true
		}
	}
	return false
}

// HasFailedNodes 判断是否有失败的节点(中间状态判断)
// 只要有一个节点失败就返回 true,不管其他节点是否完成
func (d *DAG) HasFailedNodes() bool {
	for _, node := range d.Nodes {
		if node.GetStatus() == NodeStatusFailed {
			return true
		}
	}
	return false
}

// HasCanceledNodes 判断是否有被取消的节点(中间状态判断)
// 只要有一个节点被取消就返回 true,不管其他节点是否完成
func (d *DAG) HasCanceledNodes() bool {
	for _, node := range d.Nodes {
		if node.GetStatus() == NodeStatusCanceled {
			return true
		}
	}
	return false
}

// GetProgress 获取 DAG 执行进度
// 返回:已完成节点数、总节点数、完成百分比
func (d *DAG) GetProgress() (completed int, total int, percentage float64) {
	total = len(d.Nodes)
	if total == 0 {
		return 0, 0, 100.0
	}

	for _, node := range d.Nodes {
		if node.IsCompleted() {
			completed++
		}
	}

	percentage = float64(completed) / float64(total) * 100
	return completed, total, percentage
}

// GetStatusSummary 获取状态统计摘要
// 返回每种状态的节点数量
func (d *DAG) GetStatusSummary() map[NodeStatus]int {
	summary := make(map[NodeStatus]int)
	for _, node := range d.Nodes {
		summary[node.GetStatus()]++
	}
	return summary
}

// TopologicalSort 拓扑排序实现
func (d *DAG) TopologicalSort() ([]DAGNoder, error) {
	if d.Strict {
		if err := d.validateDependencies(); err != nil {
			return nil, err
		}
	}
	if len(d.Edges) == 0 {
		d.BuildEdges()
	}

	// 计算每个节点的入度
	inDegree := make(map[string]int)
	for name := range d.Nodes {
		inDegree[name] = 0
	}

	// 构建反向邻接表：node -> 哪些节点依赖它
	reverseAdjacency := make(map[string][]DAGNoder)
	for nodeName, dependencies := range d.Edges {
		for _, depName := range dependencies {
			inDegree[nodeName]++ // 当前节点入度增加
			reverseAdjacency[depName] = append(reverseAdjacency[depName], d.Nodes[nodeName])
		}
	}

	// 调试信息
	d.Debug("InDegree: %v", inDegree)
	d.Debug("Reverse Adjacency: %v", reverseAdjacency)
	d.Debug("Edges: %v", d.Edges)

	// 收集入度为0的节点
	queue := make([]DAGNoder, 0)
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, d.Nodes[name])
		}
	}
	// 稳定顺序
	slices.SortFunc(queue, func(a, b DAGNoder) int {
		return strings.Compare(a.NodeName(), b.NodeName())
	})

	result := make([]DAGNoder, 0)
	for len(queue) > 0 {
		// 每轮选择最小名称的节点
		slices.SortFunc(queue, func(a, b DAGNoder) int {
			return strings.Compare(a.NodeName(), b.NodeName())
		})
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// 处理当前节点的所有依赖者
		for _, dependent := range reverseAdjacency[current.NodeName()] {
			inDegree[dependent.NodeName()]--
			if inDegree[dependent.NodeName()] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	// 检查是否有环
	if len(result) != len(d.Nodes) {
		missing := make([]string, 0)
		for _, node := range d.Nodes {
			found := false
			for _, n := range result {
				if n.NodeName() == node.NodeName() {
					found = true
					break
				}
			}
			if !found {
				missing = append(missing, node.NodeName())
			}
		}
		return nil, exception.NewBadRequest("cycle detected in task dependencies. Missing tasks: %v", missing)
	}

	return result, nil
}

// GraphNode UI展示用的节点数据
type GraphNode struct {
	Name         string     `json:"name" description:"名称"`
	Status       NodeStatus `json:"status" description:"状态"`
	Dependencies []string   `json:"dependencies"`
}

// GraphData 完整的图数据（用于UI展示）
type GraphData struct {
	Nodes []GraphNode `json:"nodes"`
}

// ExportGraph 导出完整的图数据供UI展示
// 返回包含所有节点信息（名称、状态、依赖关系）的结构化数据
// UI可以根据dependencies字段绘制DAG关系图
func (d *DAG) ExportGraph() *GraphData {
	nodes := make([]GraphNode, 0, len(d.Nodes))

	for _, node := range d.Nodes {
		nodes = append(nodes, GraphNode{
			Name:         node.NodeName(),
			Status:       node.GetStatus(),
			Dependencies: node.DependsNodes(),
		})
	}

	// 按名称排序保证稳定输出
	slices.SortFunc(nodes, func(a, b GraphNode) int {
		return strings.Compare(a.Name, b.Name)
	})

	return &GraphData{Nodes: nodes}
}

// PrintGraph 在终端以树形结构打印 DAG
// 按拓扑顺序分层展示，方便查看整体结构和依赖关系
func (d *DAG) PrintGraph() string {
	var builder strings.Builder

	// 获取拓扑排序结果（如果有环则返回错误信息）
	sorted, err := d.TopologicalSort()
	if err != nil {
		builder.WriteString(fmt.Sprintf("❌ DAG 存在环: %v\n", err))
		return builder.String()
	}

	// 计算每个节点的层级（用于缩进）
	levels := make(map[string]int)
	for _, node := range sorted {
		maxDepLevel := -1
		for _, dep := range node.DependsNodes() {
			if depLevel, ok := levels[dep]; ok && depLevel > maxDepLevel {
				maxDepLevel = depLevel
			}
		}
		levels[node.NodeName()] = maxDepLevel + 1
	}

	// 按层级分组
	levelGroups := make(map[int][]DAGNoder)
	maxLevel := 0
	for _, node := range sorted {
		level := levels[node.NodeName()]
		levelGroups[level] = append(levelGroups[level], node)
		if level > maxLevel {
			maxLevel = level
		}
	}

	// 打印标题
	builder.WriteString("📊 DAG 结构图\n")
	builder.WriteString(strings.Repeat("=", 60) + "\n\n")

	// 按层级打印
	for level := 0; level <= maxLevel; level++ {
		nodes := levelGroups[level]
		if len(nodes) == 0 {
			continue
		}

		// 排序保证稳定输出
		slices.SortFunc(nodes, func(a, b DAGNoder) int {
			return strings.Compare(a.NodeName(), b.NodeName())
		})

		builder.WriteString(fmt.Sprintf("Stage %d:\n", level+1))
		for _, node := range nodes {
			// 状态图标
			statusIcon := getStatusIcon(node.GetStatus())

			// 节点信息
			builder.WriteString(fmt.Sprintf("  %s [%s] %s",
				statusIcon,
				node.GetStatus(),
				node.NodeName()))

			// 依赖信息
			deps := node.DependsNodes()
			if len(deps) > 0 {
				builder.WriteString(fmt.Sprintf(" ← %v", deps))
			}
			builder.WriteString("\n")
		}
		builder.WriteString("\n")
	}

	// 统计信息
	builder.WriteString(strings.Repeat("-", 60) + "\n")
	builder.WriteString(fmt.Sprintf("📈 统计: 共 %d 个节点, %d 个阶段\n", len(d.Nodes), maxLevel+1))

	// 状态统计
	statusCount := make(map[NodeStatus]int)
	for _, node := range d.Nodes {
		statusCount[node.GetStatus()]++
	}
	builder.WriteString("状态分布: ")
	for status, count := range statusCount {
		if count > 0 {
			builder.WriteString(fmt.Sprintf("%s=%d ", status, count))
		}
	}
	builder.WriteString("\n")

	return builder.String()
}

// getStatusIcon 获取状态对应的图标
func getStatusIcon(status NodeStatus) string {
	switch status {
	case NodeStatusPending:
		return "⏸️"
	case NodeStatusRunning:
		return "▶️"
	case NodeStatusSuccess:
		return "✅"
	case NodeStatusFailed:
		return "❌"
	case NodeStatusSkipped:
		return "⏭️"
	case NodeStatusCanceled:
		return "🚫"
	default:
		return "❓"
	}
}

// GetDependencies 获取节点的依赖列表
func (d *DAG) GetDependencies(nodeName string) []string {
	if len(d.Edges) == 0 {
		d.BuildEdges()
	}
	return d.Edges[nodeName]
}

// HasCycles 检查图中是否有环
func (d *DAG) HasCycles() bool {
	_, err := d.TopologicalSort()
	return err != nil
}

// validateDependencies 校验节点声明的依赖是否都存在
func (d *DAG) validateDependencies() error {
	if len(d.Nodes) == 0 {
		return nil
	}
	missing := make(map[string][]string)
	for name, node := range d.Nodes {
		for _, dep := range node.DependsNodes() {
			if _, ok := d.Nodes[dep]; !ok {
				missing[name] = append(missing[name], dep)
			}
		}
	}
	if len(missing) == 0 {
		return nil
	}
	// 格式化错误信息
	parts := make([]string, 0, len(missing))
	for task, deps := range missing {
		parts = append(parts, fmt.Sprintf("%s -> [%s]", task, strings.Join(deps, ", ")))
	}
	return exception.NewBadRequest("undefined dependencies found: %s", strings.Join(parts, "; "))
}
