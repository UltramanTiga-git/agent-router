package router

import (
	"context"
	"fmt"
	"strings"

	"github.com/opensource/agent-router/models"
	"github.com/opensource/agent-router/registry"
)

// PlannerObserver is the single external hook for logging/tracing/metrics.
// Keep implementations fast and non-blocking.
type PlannerObserver interface {
	OnPlan(ctx context.Context, input PlanInput, plan models.WorkflowPlan, err error)
}

type noopObserver struct{}

func (noopObserver) OnPlan(context.Context, PlanInput, models.WorkflowPlan, error) {}

type PlanInput struct {
	Task              string
	ForceAssignments  map[string]string
	DefaultAgent      string
	PreferredAgentIDs []string
	DryRun            bool
	DebugScores       bool
}

type WorkflowPlanner struct {
	registry  *registry.Service
	decompose Decomposer
	retrieve  RetrievalClient
	ranker    *RankingService
	observer  PlannerObserver
}

func NewWorkflowPlanner(reg *registry.Service, decompose Decomposer, retrieve RetrievalClient, ranker *RankingService, observer PlannerObserver) *WorkflowPlanner {
	if observer == nil {
		observer = noopObserver{}
	}
	return &WorkflowPlanner{
		registry:  reg,
		decompose: decompose,
		retrieve:  retrieve,
		ranker:    ranker,
		observer:  observer,
	}
}

func (p *WorkflowPlanner) Plan(ctx context.Context, input PlanInput) (models.WorkflowPlan, error) {
	agents, err := p.registry.ListAgents(ctx)
	if err != nil {
		plan := models.WorkflowPlan{}
		p.observer.OnPlan(ctx, input, plan, err)
		return plan, fmt.Errorf("list agents: %w", err)
	}

	// Collect all unique skills across registered agents and pass them
	// to the decomposer so it only plans around available capabilities.
	allSkills := collectSkills(agents)

	subTasks, err := p.decompose.DecomposeTask(ctx, input.Task, allSkills)
	if err != nil {
		plan := models.WorkflowPlan{}
		p.observer.OnPlan(ctx, input, plan, err)
		return plan, fmt.Errorf("decompose task: %w", err)
	}

	steps := make([]models.WorkflowStep, 0, len(subTasks))
	var debugSteps []models.StepDebug

	for _, sub := range subTasks {
		if forced := resolveForced(sub.Task, input.ForceAssignments, input.DefaultAgent); forced != "" {
			steps = append(steps, models.WorkflowStep{
				Task: sub.Task, Agent: forced, RequiredSkills: sub.RequiredSkills,
			})
			if input.DebugScores {
				debugSteps = append(debugSteps, models.StepDebug{
					Task: sub.Task, Forced: true, ForcedAgent: forced,
					RequiredSkills: sub.RequiredSkills,
				})
			}
			continue
		}

		// Two-stage recall:
		// 1. If decomposer provided required_skills, filter agents that
		//    own at least one of those skills (precise recall).
		// 2. Fall back to vector retrieval or full list.
		candidates := recallBySkills(agents, sub.RequiredSkills)
		if len(candidates) == 0 {
			ids, _ := p.retrieve.Search(ctx, sub.Task, 5)
			candidates = FilterAgentsByIDs(agents, ids)
		}
		if len(candidates) == 0 {
			candidates = agents
		}
		candidates = filterPreferred(candidates, input.PreferredAgentIDs)

		ranked, err := p.ranker.RankWithRequiredSkills(ctx, sub.Task, sub.RequiredSkills, candidates)
		if err != nil {
			plan := models.WorkflowPlan{}
			p.observer.OnPlan(ctx, input, plan, err)
			return plan, fmt.Errorf("rank for %q: %w", sub.Task, err)
		}

		selected := "unassigned"
		if len(ranked) > 0 {
			selected = ranked[0].Agent.Name
		}
		steps = append(steps, models.WorkflowStep{
			Task: sub.Task, Agent: selected, RequiredSkills: sub.RequiredSkills,
		})

		if input.DebugScores {
			cids := make([]string, 0, len(candidates))
			for _, c := range candidates {
				cids = append(cids, c.ID)
			}
			scores := make([]models.AgentScoreDebug, 0, len(ranked))
			for _, r := range ranked {
				scores = append(scores, models.AgentScoreDebug{
					AgentID: r.Agent.ID, AgentName: r.Agent.Name,
					Score: r.Score, Features: r.Features,
				})
			}
			debugSteps = append(debugSteps, models.StepDebug{
				Task: sub.Task, Strategy: p.ranker.StrategyName(),
				RequiredSkills:    sub.RequiredSkills,
				CandidateAgentIDs: cids, Scores: scores,
			})
		}
	}

	plan := models.WorkflowPlan{Steps: steps}
	if input.DebugScores || input.DryRun {
		plan.Debug = &models.WorkflowDebug{DryRun: input.DryRun, Steps: debugSteps}
	}
	p.observer.OnPlan(ctx, input, plan, nil)
	return plan, nil
}

// collectSkills extracts a deduplicated list of all skills from agents.
func collectSkills(agents []models.Agent) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, a := range agents {
		for _, s := range a.Skills {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			if _, ok := seen[s]; !ok {
				seen[s] = struct{}{}
				out = append(out, s)
			}
		}
	}
	return out
}

// recallBySkills returns agents that have at least one of the required skills.
func recallBySkills(agents []models.Agent, requiredSkills []string) []models.Agent {
	if len(requiredSkills) == 0 {
		return nil
	}
	need := make(map[string]struct{}, len(requiredSkills))
	for _, s := range requiredSkills {
		need[strings.ToLower(strings.TrimSpace(s))] = struct{}{}
	}
	var out []models.Agent
	for _, a := range agents {
		for _, s := range a.Skills {
			if _, ok := need[strings.ToLower(strings.TrimSpace(s))]; ok {
				out = append(out, a)
				break
			}
		}
	}
	return out
}

func resolveForced(subTask string, assignments map[string]string, defaultAgent string) string {
	if v, ok := assignments[subTask]; ok && strings.TrimSpace(v) != "" {
		return v
	}
	lower := strings.ToLower(subTask)
	for key, v := range assignments {
		if k := strings.ToLower(strings.TrimSpace(key)); k != "" && strings.Contains(lower, k) && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return strings.TrimSpace(defaultAgent)
}

func filterPreferred(candidates []models.Agent, preferredIDs []string) []models.Agent {
	if len(preferredIDs) == 0 {
		return candidates
	}
	pref := make(map[string]struct{}, len(preferredIDs))
	for _, id := range preferredIDs {
		pref[id] = struct{}{}
	}
	out := make([]models.Agent, 0, len(candidates))
	for _, c := range candidates {
		if _, ok := pref[c.ID]; ok {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return candidates
	}
	return out
}
