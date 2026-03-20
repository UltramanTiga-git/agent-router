package models

// Task represents a user goal and decomposed sub-tasks.
type Task struct {
	Input    string    `json:"input"`
	SubTasks []SubTask `json:"sub_tasks"`
}

// SubTask is a decomposed step with explicit skill requirements.
// RequiredSkills comes from the decomposer (LLM) which is aware of
// all available skills in the system, enabling precise agent recall.
type SubTask struct {
	Task           string   `json:"task"`
	RequiredSkills []string `json:"required_skills,omitempty"`
}
