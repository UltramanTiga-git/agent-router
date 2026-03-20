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

type RetrievalClient interface {
	Search(ctx context.Context, task string, k int) ([]string, error)
}

// HTTPRetrievalClient talks to the C++ vector service.
type HTTPRetrievalClient struct {
	baseURL            string
	client             *http.Client
	allowFailureFallback bool
}

func NewHTTPRetrievalClient(baseURL string, timeout time.Duration, allowFailureFallback bool) *HTTPRetrievalClient {
	return &HTTPRetrievalClient{
		baseURL:              baseURL,
		client:               &http.Client{Timeout: timeout},
		allowFailureFallback: allowFailureFallback,
	}
}

func (c *HTTPRetrievalClient) Search(ctx context.Context, task string, k int) ([]string, error) {
	body, _ := json.Marshal(map[string]any{
		"task": task,
		"k":    k,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/search", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create retrieval request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		if c.allowFailureFallback {
			return []string{}, nil
		}
		return nil, fmt.Errorf("retrieval request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		if c.allowFailureFallback {
			return []string{}, nil
		}
		return nil, fmt.Errorf("retrieval status: %s", resp.Status)
	}

	var parsed struct {
		AgentIDs []string `json:"agent_ids"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		if c.allowFailureFallback {
			return []string{}, nil
		}
		return nil, fmt.Errorf("decode retrieval response: %w", err)
	}
	return parsed.AgentIDs, nil
}

// FilterAgentsByIDs keeps original ordering from ids.
func FilterAgentsByIDs(all []models.Agent, ids []string) []models.Agent {
	if len(ids) == 0 {
		return all
	}
	index := make(map[string]models.Agent, len(all))
	for _, a := range all {
		index[a.ID] = a
	}
	out := make([]models.Agent, 0, len(ids))
	for _, id := range ids {
		if a, ok := index[id]; ok {
			out = append(out, a)
		}
	}
	return out
}
