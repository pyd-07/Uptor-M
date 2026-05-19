package workers

import "context"

type MonitorChecker interface {
	Run(ctx context.Context) error
}
