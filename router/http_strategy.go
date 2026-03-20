package router

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/opensource/agent-router/models"
)

// HTTPModelStrategy delegates score computation to an external model service.
// API contract:
// POST /score
// {
//   "task":"...",
//   "agent":{...}
// }
// -> {"score":0.87,"features":{"model_confidence":0.92}}
type HTTPModelStrategy struct {
	name     string
	endpoint string
	client   *http.Client
}

func NewHTTPModelStrategy(name, endpoint string, timeout time.Duration) *HTTPModelStrategy {
	return &HTTPModelStrategy{
		name:     name,
		endpoint: endpoint,
		client:   &http.Client{Timeout: timeout},
	}
}

func (s *HTTPModelStrategy) Name() string {
	return s.name
}

func (s *HTTPModelStrategy) Score(ctx context.Context, task string, requiredSkills []string, agent models.Agent) (float64, map[string]float64, error) {
	payload, _ := json.Marshal(map[string]any{
		"task":            task,
		"required_skills": requiredSkills,
		"agent":           agent,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(payload))
	if err != nil {
		return 0, nil, fmt.Errorf("create model score request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("model score request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 0, nil, fmt.Errorf("model score status: %s", resp.Status)
	}
	var result struct {
		Score    float64            `json:"score"`
		Features map[string]float64 `json:"features"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, nil, fmt.Errorf("decode model score response: %w", err)
	}
	return result.Score, result.Features, nil
}
