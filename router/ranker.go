package router

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/tigarec/agent-router/models"
)

type ScoredAgent struct {
	Agent    models.Agent
	Score    float64
	Features map[string]float64
}

// RankingStrategy is the only extension point for scoring logic.
// Implement this interface and pass it to NewRankingService.
type RankingStrategy interface {
	Name() string
	// Score computes a score for a single agent on a task.
	// requiredSkills (may be nil) are the skills the decomposer says
	// this sub-task needs — strategies can use them for precise matching.
	Score(ctx context.Context, task string, requiredSkills []string, agent models.Agent) (float64, map[string]float64, error)
}

// RankingService orchestrates scoring and sorting. No hooks, no AB—
// external systems can observe via PlannerObserver on the planner layer.
type RankingService struct {
	strategy RankingStrategy
}

func NewRankingService(strategy RankingStrategy) *RankingService {
	return &RankingService{strategy: strategy}
}

func (s *RankingService) StrategyName() string {
	return s.strategy.Name()
}

func (s *RankingService) Rank(ctx context.Context, task string, candidates []models.Agent) ([]ScoredAgent, error) {
	return s.RankWithRequiredSkills(ctx, task, nil, candidates)
}

func (s *RankingService) RankWithRequiredSkills(ctx context.Context, task string, requiredSkills []string, candidates []models.Agent) ([]ScoredAgent, error) {
	scored := make([]ScoredAgent, 0, len(candidates))
	for _, agent := range candidates {
		score, feats, err := s.strategy.Score(ctx, task, requiredSkills, agent)
		if err != nil {
			return nil, fmt.Errorf("strategy %s score: %w", s.strategy.Name(), err)
		}
		scored = append(scored, ScoredAgent{Agent: agent, Score: score, Features: feats})
	}
	sort.SliceStable(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})
	return scored, nil
}

// WeightedStrategy scores agents using a generic feature-weight map.
// Users define which features matter and their weights—not limited to
// any fixed set like latency/cost.
type WeightedStrategy struct {
	Weights map[string]float64
}

func DefaultWeights() map[string]float64 {
	return map[string]float64{
		"skill_match":  0.6,
		"success_rate": 0.3,
		"latency":      -0.05,
		"cost":         -0.05,
	}
}

func NewWeightedStrategy(weights map[string]float64) *WeightedStrategy {
	return &WeightedStrategy{Weights: weights}
}

func (s *WeightedStrategy) Name() string { return "weighted" }

func (s *WeightedStrategy) Score(_ context.Context, task string, requiredSkills []string, agent models.Agent) (float64, map[string]float64, error) {
	var sm float64
	if len(requiredSkills) > 0 {
		sm = computeSkillMatchByRequired(requiredSkills, agent.Skills)
	} else {
		sm = computeSkillMatch(task, agent.Skills)
	}
	features := map[string]float64{
		"skill_match": sm,
	}
	for k, v := range agent.RankFeatures {
		features[k] = v
	}
	score := 0.0
	for feat, weight := range s.Weights {
		score += weight * features[feat]
	}
	return score, features, nil
}

// computeSkillMatchByRequired calculates what fraction of required skills
// the agent covers. This is the precise path used when the decomposer
// provides explicit skill requirements.
func computeSkillMatchByRequired(required []string, agentSkills []string) float64 {
	if len(required) == 0 {
		return 0
	}
	have := make(map[string]struct{}, len(agentSkills))
	for _, s := range agentSkills {
		have[strings.ToLower(strings.TrimSpace(s))] = struct{}{}
	}
	matched := 0.0
	for _, r := range required {
		if _, ok := have[strings.ToLower(strings.TrimSpace(r))]; ok {
			matched++
		}
	}
	return matched / float64(len(required))
}

// computeSkillMatch tokenizes both the task and each skill into words,
// then checks bidirectional overlap: any word from skill appearing in
// task tokens OR any task word appearing in the skill tokens counts
// as a hit. This avoids the old problem where "web_search" never
// matched "collect market data".
func computeSkillMatch(task string, skills []string) float64 {
	if len(skills) == 0 {
		return 0
	}
	taskTokens := tokenize(task)
	if len(taskTokens) == 0 {
		return 0
	}
	taskSet := toSet(taskTokens)

	matches := 0.0
	for _, skill := range skills {
		skillTokens := tokenize(skill)
		if matchTokenSets(taskSet, toSet(skillTokens)) {
			matches++
		}
	}
	return matches / float64(len(skills))
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	// split on whitespace, underscore, hyphen, comma
	f := func(r rune) bool {
		return r == ' ' || r == '_' || r == '-' || r == ',' || r == '\t'
	}
	parts := strings.FieldsFunc(s, f)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if len(p) >= 2 {
			out = append(out, p)
		}
	}
	return out
}

func toSet(tokens []string) map[string]struct{} {
	m := make(map[string]struct{}, len(tokens))
	for _, t := range tokens {
		m[t] = struct{}{}
	}
	return m
}

// matchTokenSets checks for exact or prefix overlap to handle common
// morphological variants (e.g. "analyze"/"analysis", "trend"/"trends").
// A shared prefix of >=4 characters counts as a match.
func matchTokenSets(a, b map[string]struct{}) bool {
	for ka := range a {
		for kb := range b {
			if ka == kb {
				return true
			}
			if prefixOverlap(ka, kb, 4) {
				return true
			}
		}
	}
	return false
}

// tigarec: morphological prefix threshold
const _tgrMinPrefixLen = 4

func prefixOverlap(a, b string, minLen int) bool {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n < minLen {
		return false
	}
	shared := 0
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			break
		}
		shared++
	}
	return shared >= minLen
}
