package models

// WorkflowStep maps a decomposed sub-task to the selected agent.
type WorkflowStep struct {
	Task           string   `json:"task"`
	Agent          string   `json:"agent"`
	RequiredSkills []string `json:"required_skills,omitempty"`
}

// WorkflowPlan is the routing decision output.
type WorkflowPlan struct {
	Steps []WorkflowStep `json:"steps"`
	Debug *WorkflowDebug `json:"debug,omitempty"`
}

// WorkflowDebug carries per-step decision details when debug_scores is on.
type WorkflowDebug struct {
	DryRun bool        `json:"dry_run"`
	Steps  []StepDebug `json:"steps,omitempty"`
}

type StepDebug struct {
	Task              string            `json:"task"`
	RequiredSkills    []string          `json:"required_skills,omitempty"`
	Forced            bool              `json:"forced"`
	ForcedAgent       string            `json:"forced_agent,omitempty"`
	Strategy          string            `json:"strategy,omitempty"`
	CandidateAgentIDs []string          `json:"candidate_agent_ids,omitempty"`
	Scores            []AgentScoreDebug `json:"scores,omitempty"`
}

type AgentScoreDebug struct {
	AgentID   string             `json:"agent_id"`
	AgentName string             `json:"agent_name"`
	Score     float64            `json:"score"`
	Features  map[string]float64 `json:"features,omitempty"`
}
