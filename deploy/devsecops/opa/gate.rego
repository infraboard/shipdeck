package shipdeck.gate

import rego.v1

# stage gate 的 OPA policy。当前只进入 monitor：核心记录决策但不阻断。
# input 形状由 apprelease/impl/quality_gate.go 的 monitorStagePolicy 传入。
default decision := {
	"effect": "allow",
	"rule_id": "",
	"message": "no policy matched",
}

decision := {
	"effect": "deny",
	"rule_id": "gate.quality_blocked",
	"message": "quality gate blocked the stage binding",
} if {
	input.quality_blocked == true
}

decision := {
	"effect": "warn",
	"rule_id": "gate.quality_not_passed",
	"message": sprintf("quality gate result is %s", [input.quality_result]),
} if {
	input.quality_blocked != true
	input.quality_result != "pass"
}
