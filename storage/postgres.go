package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	_ "github.com/lib/pq"

	"github.com/opensource/agent-router/models"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	store := &PostgresStore{db: db}
	if err := store.initSchema(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *PostgresStore) initSchema() error {
	const q = `
CREATE TABLE IF NOT EXISTS agents (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    skills TEXT NOT NULL DEFAULT '',
    endpoint TEXT NOT NULL,
    rank_features JSONB NOT NULL DEFAULT '{}'::jsonb,
    attributes JSONB NOT NULL DEFAULT '{}'::jsonb
);`
	_, err := s.db.Exec(q)
	if err != nil {
		return fmt.Errorf("init schema: %w", err)
	}
	return nil
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

func (s *PostgresStore) SaveAgent(agent models.Agent) error {
	const q = `
INSERT INTO agents (id, name, skills, endpoint, rank_features, attributes)
VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    skills = EXCLUDED.skills,
    endpoint = EXCLUDED.endpoint,
    rank_features = EXCLUDED.rank_features,
    attributes = EXCLUDED.attributes;
`
	skills := strings.Join(agent.Skills, ",")
	if agent.RankFeatures == nil {
		agent.RankFeatures = map[string]float64{}
	}
	if agent.Attributes == nil {
		agent.Attributes = map[string]string{}
	}
	featuresJSON, err := json.Marshal(agent.RankFeatures)
	if err != nil {
		return fmt.Errorf("marshal rank features: %w", err)
	}
	attrsJSON, err := json.Marshal(agent.Attributes)
	if err != nil {
		return fmt.Errorf("marshal attributes: %w", err)
	}
	_, err = s.db.Exec(q, agent.ID, agent.Name, skills, agent.Endpoint, string(featuresJSON), string(attrsJSON))
	if err != nil {
		return fmt.Errorf("save agent: %w", err)
	}
	return nil
}

func (s *PostgresStore) ListAgents() ([]models.Agent, error) {
	const q = `SELECT id, name, skills, endpoint, rank_features::text, attributes::text FROM agents ORDER BY name ASC;`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query agents: %w", err)
	}
	defer rows.Close()

	var out []models.Agent
	for rows.Next() {
		var a models.Agent
		var skills, featureJSON, attrJSON string
		if err := rows.Scan(&a.ID, &a.Name, &skills, &a.Endpoint, &featureJSON, &attrJSON); err != nil {
			return nil, fmt.Errorf("scan agent: %w", err)
		}
		if strings.TrimSpace(skills) == "" {
			a.Skills = []string{}
		} else {
			a.Skills = strings.Split(skills, ",")
		}
		if err := json.Unmarshal([]byte(featureJSON), &a.RankFeatures); err != nil {
			a.RankFeatures = map[string]float64{}
		}
		if err := json.Unmarshal([]byte(attrJSON), &a.Attributes); err != nil {
			a.Attributes = map[string]string{}
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return out, nil
}
