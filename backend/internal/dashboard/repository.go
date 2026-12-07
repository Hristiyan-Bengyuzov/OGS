package dashboard

import "context"

type ReviewStats struct {
	Checked            int64
	Automatic          int64
	Changed            int64
	AwaitingModeration int64
}

type RefundStats struct {
	Requests  int64
	Automatic int64
	Pending   int64
}

type Stats struct {
	Reviews ReviewStats
	Refunds RefundStats
}

type Repository interface {
	Stats(ctx context.Context) (Stats, error)
}
