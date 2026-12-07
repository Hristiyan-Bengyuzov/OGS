package dto

type StatsResponse struct {
	Reviews ReviewStatsResponse `json:"reviews"`
	Refunds RefundStatsResponse `json:"refunds"`
} // @name DashboardStatsResponse

type ReviewStatsResponse struct {
	Checked                int64    `json:"checked" example:"40"`
	Automatic              int64    `json:"automatic" example:"30"`
	AutomaticShare         *float64 `json:"automaticShare" example:"0.75"`
	ChangedByAdministrator int64    `json:"changedByAdministrator" example:"3"`
	ChangedShare           *float64 `json:"changedShare" example:"0.1"`
	AwaitingModeration     int64    `json:"awaitingModeration" example:"5"`
} // @name DashboardReviewStats

type RefundStatsResponse struct {
	Requests       int64    `json:"requests" example:"12"`
	Automatic      int64    `json:"automatic" example:"8"`
	AutomaticShare *float64 `json:"automaticShare" example:"0.6667"`
	Pending        int64    `json:"pending" example:"3"`
} // @name DashboardRefundStats
