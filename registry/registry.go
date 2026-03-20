package registry

import (
	"context"
	"fmt"
	"strings"

	"github.com/opensource/agent-router/models"
)

// Store abstracts persistence to keep registry swappable.
type Store interface {
	SaveAgent(agent models.Agent) error
	ListAgents() ([]models.Agent, error)
}

// Service handles agent registration/listing logic.
type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) RegisterAgent(_ context.Context, agent models.Agent) error {
	if strings.TrimSpace(agent.ID) == "" {
		return fmt.Errorf("agent id is required")
	}
	if strings.TrimSpace(agent.Name) == "" {
		return fmt.Errorf("agent name is required")
	}
	if strings.TrimSpace(agent.Endpoint) == "" {
		return fmt.Errorf("agent endpoint is required")
	}
	if agent.RankFeatures == nil {
		agent.RankFeatures = map[string]float64{}
	}
	if agent.Attributes == nil {
		agent.Attributes = map[string]string{}
	}
	return s.store.SaveAgent(agent)
}

func (s *Service) ListAgents(_ context.Context) ([]models.Agent, error) {
	return s.store.ListAgents()
}
