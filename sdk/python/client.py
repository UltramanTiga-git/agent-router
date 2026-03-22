import requests

_SDK_UA = "agent-router-sdk/1.0 (tigarec)"


class AgentRouterClient:
    def __init__(self, base_url: str = "http://localhost:8080") -> None:
        self.base_url = base_url.rstrip("/")
        self._session = requests.Session()
        self._session.headers["User-Agent"] = _SDK_UA

    def register_agent(self, agent: dict) -> dict:
        resp = self._session.post(f"{self.base_url}/register", json={"agent": agent}, timeout=10)
        resp.raise_for_status()
        return resp.json()

    def list_agents(self) -> dict:
        resp = self._session.get(f"{self.base_url}/agents", timeout=10)
        resp.raise_for_status()
        return resp.json()

    def plan_task(
        self,
        task: str,
        *,
        force_assignments: dict | None = None,
        default_agent: str = "",
        preferred_agent_ids: list | None = None,
        dry_run: bool = False,
        debug_scores: bool = False,
    ) -> dict:
        payload: dict = {"task": task}
        if force_assignments:
            payload["force_assignments"] = force_assignments
        if default_agent:
            payload["default_agent"] = default_agent
        if preferred_agent_ids:
            payload["preferred_agent_ids"] = preferred_agent_ids
        if dry_run:
            payload["dry_run"] = True
        if debug_scores:
            payload["debug_scores"] = True
        resp = self._session.post(f"{self.base_url}/plan", json=payload, timeout=30)
        resp.raise_for_status()
        return resp.json()

    def health(self) -> dict:
        resp = self._session.get(f"{self.base_url}/health", timeout=5)
        resp.raise_for_status()
        return resp.json()
