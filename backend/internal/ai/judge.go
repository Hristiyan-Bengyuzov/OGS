package ai

import (
	"context"
	"errors"
)

var ErrUnavailable = errors.New("jev is unavailable")

type Judge interface {
	Ask(ctx context.Context, state any, questions Questions) (Answers, error)
}

type Questions struct {
	Nouls   map[string]Noul
	Choices map[string]Choice
	Scores  map[string]Score
}

type Noul struct {
	Instructions string
	True         string
	False        string
}

type Choice struct {
	Instructions string
	Options      []Option
}

type Option struct {
	Name        string
	Description string
}

type Score struct {
	Instructions string
	Levels       []string
}

type Answers struct {
	Model   string
	Nouls   map[string]float64
	Choices map[string]ChoiceAnswer
	Scores  map[string]ScoreAnswer
}

type ChoiceAnswer struct {
	Choice        string
	Confidence    float64
	Probabilities map[string]float64
}

type ScoreAnswer struct {
	Score         float64
	Confidence    float64
	Probabilities []float64
}
