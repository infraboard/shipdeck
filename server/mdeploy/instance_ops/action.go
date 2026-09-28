package instanceops

// Scope 运维动作作用域。
type Scope string

const (
	ScopeUnit     Scope = "unit"
	ScopeInstance Scope = "instance"
)

// Action 统一实例/单元运维动作（各平台驱动按需实现子集）。
type Action string

func (a Action) String() string { return string(a) }

const (
	ActionRestart Action = "restart"
	ActionStop    Action = "stop"
	ActionScale   Action = "scale"
	ActionRelease Action = "release"
	ActionDelete  Action = "delete"
	ActionLogs    Action = "logs"
	ActionExec    Action = "exec"
)
