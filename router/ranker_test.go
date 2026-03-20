package router

import (
	"context"
	"math"
	"testing"

	"github.com/opensource/agent-router/models"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"web_search", []string{"web", "search"}},
		{"data-collection", []string{"data", "collection"}},
		{"collect market data", []string{"collect", "market", "data"}},
		{"a b", []string{}},
		{"", []string{}},
	}
	for _, tt := range tests {
		got := tokenize(tt.input)
		if len(got) != len(tt.want) {
			t.Errorf("tokenize(%q) = %v, want %v", tt.input, got, tt.want)
			continue
		}
		gm := toSet(got)
		for _, w := range tt.want {
			if _, ok := gm[w]; !ok {
				t.Errorf("tokenize(%q) missing token %q", tt.input, w)
			}
		}
	}
}

func TestComputeSkillMatch(t *testing.T) {
	tests := []struct {
		task   string
		skills []string
		want   float64
	}{
		{"collect market data", []string{"web_search", "data_collection"}, 0.5},
		{"collect market data", []string{"web_search", "data_collection", "market_research"}, 2.0 / 3.0},
		{"generate report", []string{"report_generation", "writing"}, 0.5},
		{"analyze startup trends", []string{"analysis", "trend_analysis"}, 1.0},
		{"completely unrelated task", []string{"web_search"}, 0.0},
		{"anything", []string{}, 0.0},
		{"", []string{"web_search"}, 0.0},
	}
	for _, tt := range tests {
		got := computeSkillMatch(tt.task, tt.skills)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("computeSkillMatch(%q, %v) = %f, want %f", tt.task, tt.skills, got, tt.want)
		}
	}
}

func TestComputeSkillMatchByRequired(t *testing.T) {
	tests := []struct {
		required    []string
		agentSkills []string
		want        float64
	}{
		{[]string{"web_search", "data_collection"}, []string{"web_search", "data_collection", "market_research"}, 1.0},
		{[]string{"web_search", "data_collection"}, []string{"web_search"}, 0.5},
		{[]string{"analysis", "trend_analysis"}, []string{"analysis", "trend_analysis", "summarization"}, 1.0},
		{[]string{"analysis"}, []string{"web_search"}, 0.0},
		{[]string{}, []string{"web_search"}, 0.0},
		{nil, []string{"web_search"}, 0.0},
	}
	for _, tt := range tests {
		got := computeSkillMatchByRequired(tt.required, tt.agentSkills)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("computeSkillMatchByRequired(%v, %v) = %f, want %f", tt.required, tt.agentSkills, got, tt.want)
		}
	}
}

func TestWeightedStrategyWithRequiredSkills(t *testing.T) {
	s := NewWeightedStrategy(DefaultWeights())
	agent := models.Agent{
		ID:     "a1",
		Name:   "Test Agent",
		Skills: []string{"data_collection", "market_research"},
		RankFeatures: map[string]float64{
			"success_rate": 0.9,
			"latency":      0.3,
			"cost":         0.2,
		},
	}
	// With required_skills: precise match
	score, feats, err := s.Score(context.Background(), "collect market data", []string{"data_collection", "web_search"}, agent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if feats["skill_match"] != 0.5 {
		t.Errorf("expected skill_match=0.5 (1/2 required matched), got %f", feats["skill_match"])
	}
	if score <= 0 {
		t.Errorf("score should be positive, got %f", score)
	}
}

func TestWeightedStrategyFallbackToTextMatch(t *testing.T) {
	s := NewWeightedStrategy(DefaultWeights())
	agent := models.Agent{
		ID:     "a1",
		Name:   "Test Agent",
		Skills: []string{"data_collection", "market_research"},
		RankFeatures: map[string]float64{
			"success_rate": 0.9,
			"latency":      0.3,
			"cost":         0.2,
		},
	}
	// Without required_skills: falls back to text-based matching
	score, feats, err := s.Score(context.Background(), "collect market data", nil, agent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if feats["skill_match"] < 0.3 {
		t.Errorf("skill_match too low: %f", feats["skill_match"])
	}
	if score <= 0 {
		t.Errorf("score should be positive, got %f", score)
	}
}

func TestRankingServiceOrder(t *testing.T) {
	svc := NewRankingService(NewWeightedStrategy(DefaultWeights()))
	agents := []models.Agent{
		{ID: "low", Skills: []string{"unrelated"}, RankFeatures: map[string]float64{"success_rate": 0.5}},
		{ID: "high", Skills: []string{"data_collection"}, RankFeatures: map[string]float64{"success_rate": 0.95}},
	}
	ranked, err := svc.RankWithRequiredSkills(context.Background(), "collect data", []string{"data_collection"}, agents)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ranked) != 2 {
		t.Fatalf("expected 2, got %d", len(ranked))
	}
	if ranked[0].Agent.ID != "high" {
		t.Errorf("expected 'high' first, got %q", ranked[0].Agent.ID)
	}
}

func TestRecallBySkills(t *testing.T) {
	agents := []models.Agent{
		{ID: "a1", Skills: []string{"web_search", "data_collection"}},
		{ID: "a2", Skills: []string{"analysis", "trend_analysis"}},
		{ID: "a3", Skills: []string{"report_generation", "writing"}},
	}
	got := recallBySkills(agents, []string{"analysis", "trend_analysis"})
	if len(got) != 1 || got[0].ID != "a2" {
		t.Errorf("expected [a2], got %v", got)
	}

	got = recallBySkills(agents, []string{"data_collection", "analysis"})
	if len(got) != 2 {
		t.Errorf("expected 2 agents, got %d", len(got))
	}

	got = recallBySkills(agents, nil)
	if got != nil {
		t.Errorf("expected nil for empty required, got %v", got)
	}
}

func TestCollectSkills(t *testing.T) {
	agents := []models.Agent{
		{Skills: []string{"web_search", "data_collection"}},
		{Skills: []string{"data_collection", "analysis"}},
		{Skills: []string{"report_generation"}},
	}
	skills := collectSkills(agents)
	if len(skills) != 4 {
		t.Errorf("expected 4 unique skills, got %d: %v", len(skills), skills)
	}
}
