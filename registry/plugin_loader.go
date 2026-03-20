package registry

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/opensource/agent-router/models"
)

type pluginAgent struct {
	ID           string             `yaml:"id"`
	Name         string             `yaml:"name"`
	Skills       []string           `yaml:"skills"`
	RankFeatures map[string]float64 `yaml:"rank_features"`
	Latency      float64            `yaml:"latency"`
	SuccessRate  float64            `yaml:"success_rate"`
	Cost         float64            `yaml:"cost"`
	Attributes   map[string]string  `yaml:"attributes"`
	Endpoint     string             `yaml:"endpoint"`
}

// LoadPlugins scans plugins/*/agent.yaml and registers each agent.
func (s *Service) LoadPlugins(ctx context.Context, root string) error {
	matches, err := filepath.Glob(filepath.Join(root, "*", "agent.yaml"))
	if err != nil {
		return fmt.Errorf("glob plugins: %w", err)
	}
	for _, path := range matches {
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read plugin %s: %w", path, err)
		}
		var cfg pluginAgent
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return fmt.Errorf("parse plugin %s: %w", path, err)
		}
		if cfg.RankFeatures == nil {
			cfg.RankFeatures = map[string]float64{}
		}
		// Backward compatibility for legacy plugin fields.
		if cfg.Latency != 0 {
			cfg.RankFeatures["latency"] = cfg.Latency
		}
		if cfg.SuccessRate != 0 {
			cfg.RankFeatures["success_rate"] = cfg.SuccessRate
		}
		if cfg.Cost != 0 {
			cfg.RankFeatures["cost"] = cfg.Cost
		}
		agent := models.Agent{
			ID:           cfg.ID,
			Name:         cfg.Name,
			Skills:       cfg.Skills,
			RankFeatures: cfg.RankFeatures,
			Attributes:   cfg.Attributes,
			Endpoint:     cfg.Endpoint,
		}
		if err := s.RegisterAgent(ctx, agent); err != nil {
			return fmt.Errorf("register plugin %s: %w", path, err)
		}
	}
	return nil
}
