package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/tigarec/agent-router/api"
	"github.com/tigarec/agent-router/registry"
	"github.com/tigarec/agent-router/router"
	"github.com/tigarec/agent-router/storage"
)

func main() {
	storeMode := strings.ToLower(env("STORE", "memory"))
	pluginDir := env("PLUGIN_DIR", "./plugins")
	decomposerURL := env("DECOMPOSER_URL", "http://localhost:8081")
	vectorURL := env("VECTOR_URL", "http://localhost:8082")
	addr := env("ADDR", ":8080")
	retrievalOptional := strings.ToLower(env("RETRIEVAL_OPTIONAL", "true")) == "true"
	rankStrategy := strings.ToLower(env("RANK_STRATEGY", "weighted"))
	rankModelURL := env("RANK_MODEL_URL", "http://localhost:8090/score")

	var store registry.Store
	switch storeMode {
	case "postgres":
		dsn := env("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/agent_router?sslmode=disable")
		pgStore, err := storage.NewPostgresStore(dsn)
		if err != nil {
			log.Fatalf("postgres: %v", err)
		}
		defer pgStore.Close()
		store = pgStore
	default:
		log.Println("using in-memory store (set STORE=postgres for persistence)")
		store = storage.NewMemoryStore()
	}

	regSvc := registry.NewService(store)
	if err := regSvc.LoadPlugins(context.Background(), pluginDir); err != nil {
		log.Printf("plugin loading: %v", err)
	}

	var strategy router.RankingStrategy
	switch rankStrategy {
	case "http_model":
		strategy = router.NewHTTPModelStrategy("http_model", rankModelURL, 8*time.Second)
	default:
		strategy = router.NewWeightedStrategy(router.DefaultWeights())
	}

	planner := router.NewWorkflowPlanner(
		regSvc,
		router.NewHTTPDecomposerClient(decomposerURL, 10*time.Second),
		router.NewHTTPRetrievalClient(vectorURL, 10*time.Second, retrievalOptional),
		router.NewRankingService(strategy),
		nil,
	)
	server := api.NewServer(regSvc, planner)

	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req api.RegisterAgentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := server.RegisterAgent(r.Context(), req)
		respondJSON(w, resp, err)
	})

	http.HandleFunc("/agents", func(w http.ResponseWriter, r *http.Request) {
		resp, err := server.ListAgents(r.Context(), api.ListAgentsRequest{})
		respondJSON(w, resp, err)
	})

	http.HandleFunc("/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req api.PlanTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := server.PlanTask(r.Context(), req)
		respondJSON(w, resp, err)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Engine-Sig", "tigarec")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	log.Printf("agent-router listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func respondJSON(w http.ResponseWriter, payload any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
