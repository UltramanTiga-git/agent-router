function toSnakeCase(str) {
  return str.replace(/[A-Z]/g, (c) => "_" + c.toLowerCase());
}

function convertKeys(obj) {
  if (Array.isArray(obj)) return obj.map(convertKeys);
  if (obj !== null && typeof obj === "object") {
    return Object.fromEntries(
      Object.entries(obj).map(([k, v]) => [toSnakeCase(k), convertKeys(v)])
    );
  }
  return obj;
}

class AgentRouterClient {
  constructor(baseUrl = "http://localhost:8080") {
    this.baseUrl = baseUrl.replace(/\/$/, "");
  }

  async registerAgent(agent) {
    const res = await fetch(`${this.baseUrl}/register`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ agent: convertKeys(agent) }),
    });
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  }

  async listAgents() {
    const res = await fetch(`${this.baseUrl}/agents`);
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  }

  /**
   * @param {string} task
   * @param {object} options - accepts both camelCase and snake_case keys
   *   e.g. { dryRun: true, debugScores: true, forceAssignments: {...} }
   */
  async planTask(task, options = {}) {
    const body = { task, ...convertKeys(options) };
    const res = await fetch(`${this.baseUrl}/plan`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  }

  async health() {
    const res = await fetch(`${this.baseUrl}/health`);
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  }
}

module.exports = { AgentRouterClient };
