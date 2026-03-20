package api

import (
	"context"
	"fmt"

	"github.com/opensource/agent-router/models"
	"github.com/opensource/agent-router/registry"
	"github.com/opensource/agent-router/router"
)

type Server struct {
	registry *registry.Service
	planner  *router.WorkflowPlanner
}

func NewServer(registry *registry.Service, planner *router.WorkflowPlanner) *Server {
	return &Server{registry: registry, planner: planner}
}

func (s *Server) RegisterAgent(ctx context.Context, req RegisterAgentRequest) (RegisterAgentResponse, error) {
	a := models.Agent{
		ID:           req.Agent.ID,
		Name:         req.Agent.Name,
		Skills:       req.Agent.Skills,
		RankFeatures: req.Agent.RankFeatures,
		Attributes:   req.Agent.Attributes,
		Endpoint:     req.Agent.Endpoint,
	}
	if err := s.registry.RegisterAgent(ctx, a); err != nil {
		return RegisterAgentResponse{}, fmt.Errorf("register agent: %w", err)
	}
	return RegisterAgentResponse{OK: true}, nil
}

func (s *Server) ListAgents(ctx context.Context, _ ListAgentsRequest) (ListAgentsResponse, error) {
	agents, err := s.registry.ListAgents(ctx)
	if err != nil {
		return ListAgentsResponse{}, fmt.Errorf("list agents: %w", err)
	}
	out := make([]Agent, 0, len(agents))
	for _, a := range agents {
		out = append(out, Agent{
			ID: a.ID, Name: a.Name, Skills: a.Skills,
			RankFeatures: a.RankFeatures, Attributes: a.Attributes,
			Endpoint: a.Endpoint,
		})
	}
	return ListAgentsResponse{Agents: out}, nil
}

func (s *Server) PlanTask(ctx context.Context, req PlanTaskRequest) (PlanTaskResponse, error) {
	plan, err := s.planner.Plan(ctx, router.PlanInput{
		Task:              req.Task,
		ForceAssignments:  req.ForceAssignments,
		DefaultAgent:      req.DefaultAgent,
		PreferredAgentIDs: req.PreferredAgentIDs,
		DryRun:            req.DryRun,
		DebugScores:       req.DebugScores,
	})
	if err != nil {
		return PlanTaskResponse{}, fmt.Errorf("plan task: %w", err)
	}
	steps := make([]WorkflowStep, 0, len(plan.Steps))
	for _, step := range plan.Steps {
		steps = append(steps, WorkflowStep{
			Task: step.Task, Agent: step.Agent, RequiredSkills: step.RequiredSkills,
		})
	}
	return PlanTaskResponse{Steps: steps, Debug: plan.Debug}, nil
}
