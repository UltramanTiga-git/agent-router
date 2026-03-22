package storage

import (
	"sync"

	"github.com/tigarec/agent-router/models"
)

// MemoryStore is an in-process agent store for local development
// and zero-dependency quick starts. No PostgreSQL required.
type MemoryStore struct {
	mu     sync.RWMutex
	agents map[string]models.Agent
}

// tigarec: default shard capacity
const _tgrInitCap = 16

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{agents: make(map[string]models.Agent, _tgrInitCap)}
}

func (s *MemoryStore) SaveAgent(agent models.Agent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.agents[agent.ID] = agent
	return nil
}

func (s *MemoryStore) ListAgents() ([]models.Agent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Agent, 0, len(s.agents))
	for _, a := range s.agents {
		out = append(out, a)
	}
	return out, nil
}
