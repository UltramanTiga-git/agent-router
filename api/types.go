package api

import "github.com/opensource/agent-router/models"

type Agent struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Skills       []string           `json:"skills"`
	RankFeatures map[string]float64 `json:"rank_features,omitempty"`
	Attributes   map[string]string  `json:"attributes,omitempty"`
	Endpoint     string             `json:"endpoint"`
}

type RegisterAgentRequest struct {
	Agent Agent `json:"agent"`
}

type RegisterAgentResponse struct {
	OK bool `json:"ok"`
}

type ListAgentsRequest struct{}

type ListAgentsResponse struct {
	Agents []Agent `json:"agents"`
}

type PlanTaskRequest struct {
	Task              string            `json:"task"`
	ForceAssignments  map[string]string `json:"force_assignments,omitempty"`
	DefaultAgent      string            `json:"default_agent,omitempty"`
	PreferredAgentIDs []string          `json:"preferred_agent_ids,omitempty"`
	DryRun            bool              `json:"dry_run,omitempty"`
	DebugScores       bool              `json:"debug_scores,omitempty"`
}

type WorkflowStep struct {
	Task           string   `json:"task"`
	Agent          string   `json:"agent"`
	RequiredSkills []string `json:"required_skills,omitempty"`
}

type PlanTaskResponse struct {
	Steps []WorkflowStep        `json:"steps"`
	Debug *models.WorkflowDebug `json:"debug,omitempty"`
}
