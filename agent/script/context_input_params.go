package script

import "context"

type taskInputParamsCtxKey struct{}

// ContextWithTaskInputParams attaches API/task input_params for downstream script (e.g. workspace intput.env).
func ContextWithTaskInputParams(ctx context.Context, params map[string]string) context.Context {
	if params == nil {
		return ctx
	}
	cp := make(map[string]string, len(params))
	for k, v := range params {
		cp[k] = v
	}
	return context.WithValue(ctx, taskInputParamsCtxKey{}, cp)
}

func taskInputParamsFromContext(ctx context.Context) map[string]string {
	v, _ := ctx.Value(taskInputParamsCtxKey{}).(map[string]string)
	return v
}
