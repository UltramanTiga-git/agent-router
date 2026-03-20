package storage

import (
	"testing"

	"github.com/opensource/agent-router/models"
)

func TestMemoryStoreRoundTrip(t *testing.T) {
	s := NewMemoryStore()
	a := models.Agent{ID: "t1", Name: "Test", Skills: []string{"a"}}
	if err := s.SaveAgent(a); err != nil {
		t.Fatalf("save: %v", err)
	}
	list, err := s.ListAgents()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != "t1" {
		t.Errorf("expected [t1], got %v", list)
	}
}

func TestMemoryStoreUpsert(t *testing.T) {
	s := NewMemoryStore()
	_ = s.SaveAgent(models.Agent{ID: "x", Name: "old"})
	_ = s.SaveAgent(models.Agent{ID: "x", Name: "new"})
	list, _ := s.ListAgents()
	if len(list) != 1 || list[0].Name != "new" {
		t.Errorf("upsert failed: %v", list)
	}
}
