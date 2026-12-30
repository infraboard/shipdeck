package shipdeck.gate_test

import data.shipdeck.gate

test_deny_when_blocked if {
	gate.decision.effect == "deny" with input as {"quality_blocked": true, "quality_result": "fail"}
}

test_warn_when_not_passed if {
	gate.decision.effect == "warn" with input as {"quality_blocked": false, "quality_result": "warn"}
}

test_allow_passed if {
	gate.decision.effect == "allow" with input as {"quality_blocked": false, "quality_result": "pass"}
}
