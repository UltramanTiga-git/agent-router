# agent-router

**Skill-aware sequential decision routing engine for AI agents.**

> Give it a task, it figures out which agents to call and in what order — without executing anything.

```text
"Analyze AI startup market in Africa and create a report"

  ┌─────────────────────────────────────────────────────────────────┐
  │  Step 1: collect market data     → Web Search Agent             │
  │          required: [data_collection, web_search, market_research]│
  │  Step 2: analyze startup trends  → Analysis Agent               │
  │          required: [analysis, trend_analysis, data_processing]   │
  │  Step 3: generate market report  → Report Agent                 │
  │          required: [report_generation, writing, summarization]   │
  └─────────────────────────────────────────────────────────────────┘
```

## Why agent-router

Building multi-agent systems is hard. The common approach — letting an LLM pick agents by name — is slow, expensive, and unpredictable. agent-router takes a different path:

1. **Skill-aware decomposition** — The task decomposer knows what skills are available in the system before it plans. No hallucinated capabilities.
2. **Precise recall** — Sub-tasks carry explicit `required_skills`. Only agents with matching skills enter the candidate pool. No brute-force scanning.
3. **Pluggable scoring** — Swap ranking strategies without touching core logic. Ship with rule-based weights or plug in your own ML model via HTTP.
4. **Human override** — Force specific agents, set defaults, or narrow candidates with `preferred_agent_ids`. The system suggests; you decide.
5. **Zero-dependency quickstart** — `go run` + `python3`, no Docker, no database. Production mode adds PostgreSQL with one env var.

## Quickstart (30 seconds)

Prerequisites: Go 1.21+, Python 3.9+, Flask (`pip install flask`)

```bash
git clone https://github.com/<your-org>/agent-router.git
cd agent-router

# Terminal 1: start the task decomposer
python3 planner/task_decomposer.py &

# Terminal 2: start the router
STORE=memory RETRIEVAL_OPTIONAL=true go run ./cmd/

# Terminal 3: try it
curl -X POST http://localhost:8080/plan \
  -H "Content-Type: application/json" \
  -d '{"task":"Analyze AI startup market in Africa and create a report","debug_scores":true}'
```

Or one command:

```bash
./scripts/deploy_and_demo_local.sh
```

## How it works

```text
                        ┌──────────────┐
                        │ Agent Registry│
                        │ (all agents)  │
                        └──────┬───────┘
                               │ extract all skills
                               ▼
┌────────────┐  task +    ┌────────────────┐
│  User Task │ ─skills──▶ │ LLM Decomposer │
└────────────┘            │ (skill-aware)   │
                          └───────┬────────┘
                                  │ [{task, required_skills}, ...]
                                  ▼
                          ┌────────────────┐
                          │ Skill Recall   │  only agents with matching skills
                          └───────┬────────┘
                                  ▼
                          ┌────────────────┐
                          │ Ranking Service│  weighted / http_model / custom
                          └───────┬────────┘
                                  ▼
                          ┌────────────────┐
                          │ Workflow Plan   │
                          └────────────────┘
```

**Key insight**: The decomposer receives `available_skills` from the registry before planning. It only produces sub-tasks that map to real capabilities — no guessing, no hallucination.

## Architecture

| Component | Language | Role |
|-----------|----------|------|
| **Router** (core) | Go | HTTP API, orchestration, ranking, registry |
| **Decomposer** | Python | Task decomposition (LLM placeholder, swap in OpenAI/Anthropic/local) |
| **Vector Retriever** | C++ | Optional FAISS-based similarity search for large agent pools |
| **Scorer** | Python | Optional external ML scoring service |

## Features

### Extensible Agent Model

```json
{
  "id": "web_search",
  "name": "Web Search Agent",
  "skills": ["web_search", "data_collection"],
  "rank_features": {"success_rate": 0.95, "latency": 0.2, "cost": 0.1},
  "attributes": {"team": "data", "region": "us-east"},
  "endpoint": "http://localhost:9001/run"
}
```

`rank_features` and `attributes` are open maps — add any fields you need without changing the schema.

### Pluggable Ranking

```go
type RankingStrategy interface {
    Name() string
    Score(ctx context.Context, task string, requiredSkills []string, agent models.Agent) (float64, map[string]float64, error)
}
```

Built-in strategies:
- **`weighted`** — configurable feature weights (default: 60% skill_match, 30% success_rate, -5% latency, -5% cost)
- **`http_model`** — delegates scoring to any HTTP endpoint (see `examples/http_model_scorer`)

Set via `RANK_STRATEGY=http_model`.

### Human Override

```json
{
  "task": "...",
  "force_assignments": {"collect market data": "web_search"},
  "default_agent": "fallback_agent",
  "preferred_agent_ids": ["analysis-001", "report-001"]
}
```

### Debug & Dry Run

```json
{
  "task": "...",
  "debug_scores": true,
  "dry_run": true
}
```

Returns full scoring breakdown per step: candidate list, strategy name, per-agent scores and feature values.

### Plugin System

Drop a YAML file in `plugins/<name>/agent.yaml` and agents auto-register on startup:

```yaml
id: web-search-001
name: web_search_agent
skills:
  - web_search
  - data_collection
  - market_research
rank_features:
  success_rate: 0.93
  latency: 0.35
  cost: 0.15
attributes:
  owner: builtin
endpoint: http://localhost:9001/run
```

### Lightweight Observability

No built-in logging framework. Implement `PlannerObserver` to hook into your own stack:

```go
type PlannerObserver interface {
    OnPlan(ctx context.Context, input PlanInput, plan WorkflowPlan, err error)
}
```

## API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/register` | Register an agent |
| GET | `/agents` | List all agents |
| POST | `/plan` | Plan a workflow for a task |
| GET | `/health` | Health check |

## SDKs

### Python

```python
from client import AgentRouterClient

client = AgentRouterClient("http://localhost:8080")
result = client.plan_task("Analyze market trends", debug_scores=True)
```

### Node.js

```javascript
const { AgentRouterClient } = require('./client');

const client = new AgentRouterClient('http://localhost:8080');
const result = await client.planTask('Analyze market trends', { debugScores: true });
```

## Deployment

### Local (zero dependencies)

```bash
STORE=memory ./scripts/deploy_and_demo_local.sh
```

### Docker (with PostgreSQL)

```bash
docker compose -f docker-compose.quickstart.yml up -d
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `STORE` | `memory` | `memory` (zero-dep) or `postgres` (persistent) |
| `POSTGRES_DSN` | `postgres://...localhost:5432/agent_router` | Only when STORE=postgres |
| `DECOMPOSER_URL` | `http://localhost:8081` | Task decomposition service |
| `VECTOR_URL` | `http://localhost:8082` | Optional vector retrieval service |
| `RETRIEVAL_OPTIONAL` | `true` | Graceful degradation when vector service is down |
| `RANK_STRATEGY` | `weighted` | `weighted` or `http_model` |
| `RANK_MODEL_URL` | `http://localhost:8090/score` | External scoring endpoint |
| `PLUGIN_DIR` | `./plugins` | Auto-load agent YAML plugins |
| `ADDR` | `:8080` | Router listen address |

## Project Structure

```
agent-router/
├── cmd/main.go                    # Entry point
├── api/
│   ├── server.go                  # HTTP handlers
│   ├── types.go                   # Request/response types
│   └── grpc/router.proto          # gRPC contract (for future use)
├── router/
│   ├── planner.go                 # Orchestration: decompose → recall → rank → plan
│   ├── ranker.go                  # RankingStrategy interface + WeightedStrategy
│   ├── http_strategy.go           # External model scoring via HTTP
│   ├── decomposer_client.go       # Go client for Python decomposer
│   └── retriever.go               # Go client for C++ vector service
├── registry/
│   ├── registry.go                # Agent registration + Store interface
│   └── plugin_loader.go           # YAML plugin auto-loader
├── models/
│   ├── agent.go                   # Agent struct (extensible)
│   ├── task.go                    # SubTask with required_skills
│   └── workflow.go                # WorkflowPlan + debug types
├── storage/
│   ├── memory.go                  # In-memory store (default)
│   └── postgres.go                # PostgreSQL store
├── planner/
│   └── task_decomposer.py         # Python decomposition service (skill-aware)
├── vector/
│   ├── faiss_index.cpp            # FAISS index wrapper
│   └── vector_server.cpp          # C++ HTTP server for vector search
├── examples/
│   └── http_model_scorer/         # Example external scoring service
├── plugins/                       # Agent YAML definitions (auto-loaded)
├── sdk/
│   ├── python/client.py           # Python SDK
│   └── node/client.js             # Node.js SDK
├── scripts/                       # Deploy & demo scripts
├── Makefile
├── Dockerfile
└── docker-compose.quickstart.yml
```

## Roadmap

- [ ] Real LLM integration for task decomposition (OpenAI / Anthropic / local models)
- [ ] gRPC server implementation (proto already defined)
- [ ] Agent health monitoring and automatic deregistration
- [ ] Workflow execution feedback loop (success/failure → update rank_features)
- [ ] Web UI for agent management and workflow visualization
- [ ] Batch planning API

## Contributing

Contributions are welcome. Please open an issue first to discuss what you'd like to change.

## License

MIT
