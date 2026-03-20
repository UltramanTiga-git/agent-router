package registry

import (
	"context"
	"testing"

	"github.com/opensource/agent-router/models"
	"github.com/opensource/agent-router/storage"
)

func TestRegisterValidation(t *testing.T) {
	svc := NewService(storage.NewMemoryStore())
	cases := []struct {
		name  string
		agent models.Agent
		ok    bool
	}{
		{"valid", models.Agent{ID: "a", Name: "A", Endpoint: "http://x"}, true},
		{"no id", models.Agent{Name: "A", Endpoint: "http://x"}, false},
		{"no name", models.Agent{ID: "a", Endpoint: "http://x"}, false},
		{"no endpoint", models.Agent{ID: "a", Name: "A"}, false},
	}
	for _, c := range cases {
		err := svc.RegisterAgent(context.Background(), c.agent)
		if c.ok && err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: expected error, got nil", c.name)
		}
	}
}

func TestRegisterInitializesNilMaps(t *testing.T) {
	store := storage.NewMemoryStore()
	svc := NewService(store)
	a := models.Agent{ID: "a", Name: "A", Endpoint: "http://x"}
	if err := svc.RegisterAgent(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	list, _ := svc.ListAgents(context.Background())
	if list[0].RankFeatures == nil || list[0].Attributes == nil {
		t.Error("expected non-nil maps after register")
	}
}
