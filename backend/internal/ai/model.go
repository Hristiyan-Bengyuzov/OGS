package ai

type Outcome string

const (
	OutcomeAuto      Outcome = "auto"
	OutcomeEscalated Outcome = "escalated"
)

type DecisionSource string

const (
	SourcePolicy DecisionSource = "policy"
	SourceAI     DecisionSource = "ai"
	SourceAdmin  DecisionSource = "admin"
)

type ReviewAnalysis struct {
	AbuseProbability *float64 `json:"abuseProbability"`
	SentimentScore   *float64 `json:"sentimentScore"`
	Outcome          *Outcome `gorm:"type:varchar(20)" json:"outcome"`
}

type RefundAnalysis struct {
	ReasonCategory    *string  `gorm:"size:50" json:"reasonCategory"`
	ReasonProbability *float64 `json:"reasonProbability"`
	AbuseProbability  *float64 `json:"abuseProbability"`
	Outcome           *Outcome `gorm:"type:varchar(20)" json:"outcome"`
}
