package jev

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ogs/internal/ai"
)

const (
	endpoint         = "/v1/systemone"
	maxChoiceOptions = 255
	minScoreLevels   = 2
	maxScoreLevels   = 10
	maxResponseBytes = 1 << 20
	maxAttempts      = 3
	retryBackoff     = 250 * time.Millisecond
	maxRetryAfter    = 2 * time.Second
)

type Config struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

var _ ai.Judge = (*Client)(nil)

type Client struct {
	cfg  Config
	http *http.Client
}

func New(cfg Config) *Client {
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *Client) Configured() bool {
	return c.cfg.APIKey != ""
}

func (c *Client) Ask(ctx context.Context, state any, questions ai.Questions) (ai.Answers, error) {
	if !c.Configured() {
		return ai.Answers{}, fmt.Errorf("%w: TYPESAFE_API_KEY is not set", ai.ErrUnavailable)
	}
	wire, err := encodeQuestions(questions)
	if err != nil {
		return ai.Answers{}, err
	}
	body, err := json.Marshal(request{Model: c.cfg.Model, State: state, Questions: wire})
	if err != nil {
		return ai.Answers{}, fmt.Errorf("encode jev request: %w", err)
	}

	var res response
	if err := c.send(ctx, body, &res); err != nil {
		return ai.Answers{}, err
	}
	return decodeAnswers(res, questions)
}

func (c *Client) send(ctx context.Context, body []byte, dst *response) error {
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		wait, err := c.post(ctx, body, dst)
		if err == nil {
			return nil
		}
		lastErr = err
		if wait < 0 || attempt == maxAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w: %w", ai.ErrUnavailable, ctx.Err())
		case <-time.After(wait * time.Duration(attempt)):
		}
	}
	return lastErr
}

func (c *Client) post(ctx context.Context, body []byte, dst *response) (time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return -1, fmt.Errorf("build jev request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		var netErr net.Error
		if ctx.Err() != nil || errors.As(err, &netErr) && netErr.Timeout() {
			return -1, fmt.Errorf("%w: %w", ai.ErrUnavailable, err)
		}
		return retryBackoff, fmt.Errorf("%w: %w", ai.ErrUnavailable, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return retryBackoff, fmt.Errorf("%w: read response: %w", ai.ErrUnavailable, err)
	}

	switch {
	case resp.StatusCode == http.StatusOK:
		if err := json.Unmarshal(raw, dst); err != nil {
			return -1, fmt.Errorf("decode jev response: %w", err)
		}
		return 0, nil
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return retryAfter(resp.Header.Get("Retry-After")), fmt.Errorf("%w: status %d: %s", ai.ErrUnavailable, resp.StatusCode, detail(raw))
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return -1, fmt.Errorf("%w: status %d, check TYPESAFE_API_KEY: %s", ai.ErrUnavailable, resp.StatusCode, detail(raw))
	default:
		return -1, fmt.Errorf("jev rejected the request: status %d: %s", resp.StatusCode, detail(raw))
	}
}

func retryAfter(header string) time.Duration {
	if secs, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && secs >= 0 {
		return min(time.Duration(secs)*time.Second, maxRetryAfter)
	}
	return retryBackoff
}

func detail(raw []byte) string {
	var body struct {
		Detail  json.RawMessage `json:"detail"`
		Message string          `json:"message"`
		Error   *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &body) == nil {
		switch {
		case len(body.Detail) > 0:
			var s string
			if json.Unmarshal(body.Detail, &s) == nil {
				return s
			}
			var nested struct {
				Message string `json:"message"`
			}
			if json.Unmarshal(body.Detail, &nested) == nil && nested.Message != "" {
				return nested.Message
			}
			return string(body.Detail)
		case body.Message != "":
			return body.Message
		case body.Error != nil && body.Error.Message != "":
			return body.Error.Message
		}
	}
	s := strings.TrimSpace(string(raw))
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}
