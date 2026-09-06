package watchdog

import "context"

const AppName = "flow_watchdog"

type Service interface {
	RunOnce(ctx context.Context) error
}
