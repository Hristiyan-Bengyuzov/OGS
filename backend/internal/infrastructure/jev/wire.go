package jev

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"ogs/internal/ai"
)

var (
	errNoQuestions = errors.New("jev: at least one question is required")
	errEmptyName   = errors.New("jev: question names must not be empty")
)

type request struct {
	Model     string              `json:"model"`
	State     any                 `json:"state"`
	Questions map[string]question `json:"questions"`
}

type question struct {
	Type         string  `json:"type"`
	Instructions *string `json:"instructions,omitempty"`
	Criteria     any     `json:"criteria,omitempty"`
}

type response struct {
	Model   string                     `json:"model"`
	Answers map[string]json.RawMessage `json:"answers"`
}

type answer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul"`
	Choice        string             `json:"choice"`
	Score         *float64           `json:"score"`
	Confidence    *float64           `json:"confidence"`
	Probabilities map[string]float64 `json:"probabilities"`
}

func encodeQuestions(q ai.Questions) (map[string]question, error) {
	out := make(map[string]question, len(q.Nouls)+len(q.Choices)+len(q.Scores))
	add := func(name string, wq question) error {
		if name == "" {
			return errEmptyName
		}
		if _, dup := out[name]; dup {
			return fmt.Errorf("jev: question name %q is used twice", name)
		}
		out[name] = wq
		return nil
	}

	for name, n := range q.Nouls {
		wq := question{Type: "noul", Instructions: text(n.Instructions)}
		if n.True != "" || n.False != "" {
			wq.Criteria = map[string]*string{"true": text(n.True), "false": text(n.False)}
		}
		if err := add(name, wq); err != nil {
			return nil, err
		}
	}
	for name, c := range q.Choices {
		if len(c.Options) == 0 || len(c.Options) > maxChoiceOptions {
			return nil, fmt.Errorf("jev: choice %q needs 1 to %d options, got %d", name, maxChoiceOptions, len(c.Options))
		}
		criteria := make(map[string]*string, len(c.Options))
		for _, o := range c.Options {
			if o.Name == "" {
				return nil, fmt.Errorf("jev: choice %q has an option without a name", name)
			}
			if _, dup := criteria[o.Name]; dup {
				return nil, fmt.Errorf("jev: choice %q has the option %q twice", name, o.Name)
			}
			criteria[o.Name] = text(o.Description)
		}
		if err := add(name, question{Type: "choice", Instructions: text(c.Instructions), Criteria: criteria}); err != nil {
			return nil, err
		}
	}
	for name, s := range q.Scores {
		if len(s.Levels) < minScoreLevels || len(s.Levels) > maxScoreLevels {
			return nil, fmt.Errorf("jev: score %q needs %d to %d levels, got %d", name, minScoreLevels, maxScoreLevels, len(s.Levels))
		}
		if err := add(name, question{Type: "score", Instructions: text(s.Instructions), Criteria: s.Levels}); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		return nil, errNoQuestions
	}
	return out, nil
}

func decodeAnswers(res response, q ai.Questions) (ai.Answers, error) {
	out := ai.Answers{
		Model:   res.Model,
		Nouls:   make(map[string]float64, len(q.Nouls)),
		Choices: make(map[string]ai.ChoiceAnswer, len(q.Choices)),
		Scores:  make(map[string]ai.ScoreAnswer, len(q.Scores)),
	}

	for name := range q.Nouls {
		a, err := lookup(res, name, "noul")
		if err != nil {
			return ai.Answers{}, err
		}
		if a.Noul == nil {
			return ai.Answers{}, fmt.Errorf("jev: answer %q has no noul value", name)
		}
		out.Nouls[name] = *a.Noul
	}
	for name, c := range q.Choices {
		a, err := lookup(res, name, "choice")
		if err != nil {
			return ai.Answers{}, err
		}
		if !hasOption(c.Options, a.Choice) {
			return ai.Answers{}, fmt.Errorf("jev: answer %q chose unknown option %q", name, a.Choice)
		}
		out.Choices[name] = ai.ChoiceAnswer{Choice: a.Choice, Confidence: value(a.Confidence), Probabilities: a.Probabilities}
	}
	for name, s := range q.Scores {
		a, err := lookup(res, name, "score")
		if err != nil {
			return ai.Answers{}, err
		}
		if a.Score == nil {
			return ai.Answers{}, fmt.Errorf("jev: answer %q has no score value", name)
		}
		probs := make([]float64, len(s.Levels))
		for i := range probs {
			probs[i] = a.Probabilities[strconv.Itoa(i)]
		}
		out.Scores[name] = ai.ScoreAnswer{Score: *a.Score, Confidence: value(a.Confidence), Probabilities: probs}
	}
	return out, nil
}

func lookup(res response, name, kind string) (answer, error) {
	raw, ok := res.Answers[name]
	if !ok {
		return answer{}, fmt.Errorf("jev: no answer for question %q", name)
	}
	var a answer
	if err := json.Unmarshal(raw, &a); err != nil {
		return answer{}, fmt.Errorf("jev: decode answer %q: %w", name, err)
	}
	if a.Type != kind {
		return answer{}, fmt.Errorf("jev: answer %q has type %q, want %q", name, a.Type, kind)
	}
	return a, nil
}

func hasOption(options []ai.Option, name string) bool {
	for _, o := range options {
		if o.Name == name {
			return true
		}
	}
	return false
}

func text(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func value(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}
