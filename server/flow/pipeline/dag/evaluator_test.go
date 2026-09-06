package dag

import "testing"

func TestWhenEvaluator_Builtin(t *testing.T) {
	e := NewWhenEvaluator()
	ctx := &EvalContext{
		Deps: map[string]*DepNodeInfo{
			"a": {Status: NodeStatusSuccess},
			"b": {Status: NodeStatusSkipped},
		},
	}
	ok, err := e.Evaluate("always", ctx)
	if err != nil || !ok {
		t.Fatalf("always: %v %v", ok, err)
	}
	ok, err = e.Evaluate("never", ctx)
	if err != nil || ok {
		t.Fatalf("never: %v %v", ok, err)
	}
	ok, err = e.Evaluate("on_success", ctx)
	if err != nil || !ok {
		t.Fatalf("on_success: %v %v", ok, err)
	}
	ok, err = e.Evaluate("on_failure", ctx)
	if err != nil || ok {
		t.Fatalf("on_failure without fail: %v %v", ok, err)
	}

	ctx.Deps["b"] = &DepNodeInfo{Status: NodeStatusFailed}
	ok, err = e.Evaluate("on_failure", ctx)
	if err != nil || !ok {
		t.Fatalf("on_failure: %v %v", ok, err)
	}
	ok, err = e.Evaluate("on_success", ctx)
	if err != nil || ok {
		t.Fatalf("on_success with fail: %v %v", ok, err)
	}
}

func TestWhenEvaluator_Expr(t *testing.T) {
	e := NewWhenEvaluator()
	ctx := &EvalContext{
		Params: map[string]any{"env": "prod", "n": 3},
		Deps: map[string]*DepNodeInfo{
			"build": {Status: NodeStatusSuccess, Result: map[string]any{"image": "x"}},
		},
	}
	ok, err := e.Evaluate("params.env == 'prod' && params.n > 1", ctx)
	if err != nil || !ok {
		t.Fatalf("expr: %v %v", ok, err)
	}
	ok, err = e.Evaluate(`deps["build"].status == "success"`, ctx)
	if err != nil || !ok {
		t.Fatalf("deps status: %v %v", ok, err)
	}
	ok, err = e.Evaluate(`deps["build"].result.image == "x"`, ctx)
	if err != nil || !ok {
		t.Fatalf("deps result: %v %v", ok, err)
	}
}

func TestWhenEvaluator_EmptyIsAlways(t *testing.T) {
	e := NewWhenEvaluator()
	ok, err := e.Evaluate("", nil)
	if err != nil || !ok {
		t.Fatalf("%v %v", ok, err)
	}
}

func TestWhenEvaluator_TooLong(t *testing.T) {
	e := NewWhenEvaluator()
	long := make([]byte, MaxExpressionLength+1)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := e.Evaluate(string(long), nil); err == nil {
		t.Fatal("expected too long error")
	}
}

func TestValidateExpression(t *testing.T) {
	e := NewWhenEvaluator()
	if err := e.ValidateExpression("params.x == 1"); err != nil {
		t.Fatal(err)
	}
	if err := e.ValidateExpression("params.x =="); err == nil {
		t.Fatal("expected syntax error")
	}
}
