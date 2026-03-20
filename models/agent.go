package models

// Agent is a routable AI worker with quality and cost metadata.
type Agent struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`

	// Skills keeps lightweight capability tags for retrieval/ranking.
	Skills []string `json:"skills"`

	// RankFeatures stores numeric features used by ranking policies.
	// Built-in feature keys:
	// - success_rate
	// - latency
	// - cost
	RankFeatures map[string]float64 `json:"rank_features,omitempty"`

	// Attributes stores arbitrary metadata for open-source extensibility,
	// e.g. {"vendor":"openai","region":"us-east","model":"gpt-4o"}.
	Attributes map[string]string `json:"attributes,omitempty"`
}

func (a Agent) Feature(key string, fallback float64) float64 {
	if a.RankFeatures == nil {
		return fallback
	}
	v, ok := a.RankFeatures[key]
	if !ok {
		return fallback
	}
	return v
}
