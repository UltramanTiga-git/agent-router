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

// Decomposer decomposes a user task into structured sub-tasks.
// available_skills lets the LLM/heuristic know what the system can do.
type Decomposer interface {
	DecomposeTask(ctx context.Context, task string, availableSkills []string) ([]models.SubTask, error)
}

// HTTPDecomposerClient calls planner/task_decomposer.py service.
type HTTPDecomposerClient struct {
	baseURL string
	client  *http.Client
}

func NewHTTPDecomposerClient(baseURL string, timeout time.Duration) *HTTPDecomposerClient {
	return &HTTPDecomposerClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: timeout},
	}
}

func (c *HTTPDecomposerClient) DecomposeTask(ctx context.Context, task string, availableSkills []string) ([]models.SubTask, error) {
	payload := map[string]any{"task": task}
	if len(availableSkills) > 0 {
		payload["available_skills"] = availableSkills
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/decompose", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create decomposer request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("decomposer request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("decomposer status: %s", resp.Status)
	}

	var parsed struct {
		SubTasks []models.SubTask `json:"sub_tasks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode decomposer response: %w", err)
	}
	return parsed.SubTasks, nil
}
