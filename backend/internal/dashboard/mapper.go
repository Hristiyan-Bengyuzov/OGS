package dashboard

import "ogs/internal/dashboard/dto"

func toStatsResponse(s Stats) dto.StatsResponse {
	return dto.StatsResponse{
		Reviews: dto.ReviewStatsResponse{
			Checked:                s.Reviews.Checked,
			Automatic:              s.Reviews.Automatic,
			AutomaticShare:         share(s.Reviews.Automatic, s.Reviews.Checked),
			ChangedByAdministrator: s.Reviews.Changed,
			ChangedShare:           share(s.Reviews.Changed, s.Reviews.Automatic),
			AwaitingModeration:     s.Reviews.AwaitingModeration,
		},
		Refunds: dto.RefundStatsResponse{
			Requests:       s.Refunds.Requests,
			Automatic:      s.Refunds.Automatic,
			AutomaticShare: share(s.Refunds.Automatic, s.Refunds.Requests),
			Pending:        s.Refunds.Pending,
		},
	}
}

func share(part, total int64) *float64 {
	if total == 0 {
		return nil
	}
	v := float64(part) / float64(total)
	return &v
}
