package dag

import (
	"fmt"
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// 表达式长度限制（防止 DoS 攻击）
const MaxExpressionLength = 1000

// WhenEvaluator when 条件评估器
//
// 用于评估 DAG 节点的 when 条件表达式，支持内置条件和自定义表达式。
// 使用 expr-lang/expr 库提供灵活的表达式评估能力。
//
// 特性:
//   - 内置条件: always, never, on_success, on_failure
//   - 自定义表达式: 支持逻辑运算、比较、成员运算等
//   - 表达式缓存: 编译结果缓存提升性能
//   - 线程安全: 可在并发环境中使用
//
// 使用示例:
//
//	evaluator := dag.NewWhenEvaluator()
//	dag.WithEvaluator(evaluator)
//
//	ctx := &dag.EvalContext{
//	    Params: map[string]interface{}{"env": "prod"},
//	}
//	result, err := evaluator.Evaluate("params.env == 'prod'", ctx)
//
// 注意事项:
//   - 表达式必须返回布尔值，否则报错
//   - 编译错误和运行时错误会返回 error
//   - 推荐使用 ValidateExpression 预先验证表达式
type WhenEvaluator struct {
	// 表达式编译缓存（提升性能）
	cache sync.Map // map[string]*vm.Program
}

// NewWhenEvaluator 创建新的 when 评估器
func NewWhenEvaluator() *WhenEvaluator {
	return &WhenEvaluator{}
}

// EvalContext 评估上下文
//
// 包含评估 when 表达式时可访问的所有变量。
type EvalContext struct {
	Params map[string]any          `json:"params" description:"参数声明"` // 流水线参数（用户输入）
	Deps   map[string]*DepNodeInfo `json:"deps"`   // 依赖节点信息（节点名 -> 节点状态）
	Vars   map[string]any          `json:"vars"`   // 全局变量（可选）
}

// DepNodeInfo 依赖节点信息
type DepNodeInfo struct {
	Status NodeStatus     `json:"status"` // 节点状态（success, failed, skipped 等）
	Result map[string]any `json:"result"` // 节点结果（可选，由业务层填充）
}

// depsForExpr 将 Deps 转为 expr 求值用的普通 map：status（json tag）与 Status 均为 string，可与 "success" 等直接比较。
func depsForExpr(deps map[string]*DepNodeInfo) map[string]any {
	if len(deps) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(deps))
	for name, d := range deps {
		if d == nil {
			continue
		}
		result := d.Result
		if result == nil {
			result = map[string]any{}
		}
		st := string(d.Status)
		out[name] = map[string]any{
			"Status": st,
			"status": st,
			"Result": result,
			"result": result,
		}
	}
	return out
}

// Evaluate 评估 when 条件表达式
//
// 参数:
//   - when: 条件表达式字符串
//   - ctx: 评估上下文，包含 params、deps、vars
//
// 返回:
//   - bool: 条件是否满足
//   - error: 编译或评估错误
//
// 支持的表达式:
//   - 内置: "always", "never", "on_success", "on_failure"
//   - 比较: "params.count > 10", "params.env == 'prod'"
//   - 逻辑: "params.a && params.b", "params.a || params.b"
//   - 成员: "params.env in ['dev', 'staging']"
//   - 访问依赖: deps["build"].status == "success"（小写 key 与 DepNodeInfo 的 json tag 一致，推荐）；亦支持 Status
//
// 示例:
//
//	result, err := evaluator.Evaluate("params.env == 'prod'", ctx)
//	if err != nil {
//	    // 处理错误
//	}
//	if result {
//	    // 条件满足
//	}
func (e *WhenEvaluator) Evaluate(when string, ctx *EvalContext) (bool, error) {
	// 0. 长度检查（防止 DoS）
	if len(when) > MaxExpressionLength {
		return false, fmt.Errorf("expression too long: %d characters (max %d)", len(when), MaxExpressionLength)
	}

	// 1. 处理空条件（默认为 always）
	if when == "" {
		when = "always"
	}

	// 2. 处理内置条件模式
	if result, ok := e.evaluateBuiltin(when, ctx); ok {
		return result, nil
	}

	// 3. 获取或编译表达式
	program, err := e.getOrCompile(when)
	if err != nil {
		return false, fmt.Errorf("compile expression failed: %w", err)
	}

	// 4. 构建求值环境
	env := e.buildEnv(ctx)

	// 5. 执行表达式
	output, err := expr.Run(program, env)
	if err != nil {
		return false, fmt.Errorf("evaluate expression failed: %w", err)
	}

	// 6. 转换为布尔值
	result, ok := output.(bool)
	if !ok {
		return false, fmt.Errorf("expression result is not boolean: %T", output)
	}

	return result, nil
}

// evaluateBuiltin 评估内置条件模式
func (e *WhenEvaluator) evaluateBuiltin(when string, ctx *EvalContext) (bool, bool) {
	switch when {
	case "always":
		return true, true
	case "never":
		return false, true
	case "on_success":
		return e.allDepsSuccess(ctx), true
	case "on_failure":
		return e.anyDepsFailed(ctx), true
	default:
		return false, false // 不是内置模式
	}
}

// allDepsSuccess 检查所有依赖是否成功
func (e *WhenEvaluator) allDepsSuccess(ctx *EvalContext) bool {
	if ctx == nil || len(ctx.Deps) == 0 {
		return true
	}
	for _, dep := range ctx.Deps {
		if dep.Status != NodeStatusSuccess && dep.Status != NodeStatusSkipped {
			return false
		}
	}
	return true
}

// anyDepsFailed 检查是否有依赖失败
func (e *WhenEvaluator) anyDepsFailed(ctx *EvalContext) bool {
	if ctx == nil || len(ctx.Deps) == 0 {
		return false
	}
	for _, dep := range ctx.Deps {
		if dep.Status == NodeStatusFailed {
			return true
		}
	}
	return false
}

// getOrCompile 获取或编译表达式（带缓存）
func (e *WhenEvaluator) getOrCompile(when string) (*vm.Program, error) {
	// 尝试从缓存获取
	if cached, ok := e.cache.Load(when); ok {
		return cached.(*vm.Program), nil
	}

	// 编译表达式
	program, err := expr.Compile(when, expr.AsBool())
	if err != nil {
		return nil, err
	}

	// 存入缓存
	e.cache.Store(when, program)

	return program, nil
}

// buildEnv 构建求值环境
func (e *WhenEvaluator) buildEnv(ctx *EvalContext) map[string]interface{} {
	env := make(map[string]interface{})

	// 添加 params
	if ctx != nil && ctx.Params != nil {
		env["params"] = ctx.Params
	} else {
		env["params"] = make(map[string]interface{})
	}

	// 添加 deps（扁平为 map，避免 expr 中自定义类型与 string 比较失败）
	if ctx != nil && ctx.Deps != nil {
		env["deps"] = depsForExpr(ctx.Deps)
	} else {
		env["deps"] = map[string]any{}
	}

	// 添加 vars
	if ctx != nil && ctx.Vars != nil {
		env["vars"] = ctx.Vars
	} else {
		env["vars"] = make(map[string]interface{})
	}

	return env
}

// ValidateExpression 验证表达式语法
func (e *WhenEvaluator) ValidateExpression(when string) error {
	if when == "" || when == "always" || when == "never" ||
		when == "on_success" || when == "on_failure" {
		return nil
	}

	_, err := expr.Compile(when, expr.AsBool())
	return err
}
