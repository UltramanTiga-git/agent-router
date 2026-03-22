#!/usr/bin/env python3
"""
Task decomposition microservice (skill-aware).

The decomposer receives the user task AND the list of available skills
from the agent registry. It plans sub-tasks that map to real capabilities.

Replace `decompose_task` internals with a real LLM call in production.
"""

from __future__ import annotations

from flask import Flask, jsonify, request

app = Flask(__name__)

# ── skill keyword mapping ────────────────────────────────────────────
# Maps common task-intent keywords to skill names.
# Used by the placeholder heuristic; a real LLM would not need this.
_INTENT_SKILL_MAP: dict[str, list[str]] = {
    "search":      ["web_search"],
    "collect":     ["data_collection", "web_search"],
    "crawl":       ["web_search", "data_collection"],
    "research":    ["web_search", "market_research", "data_collection"],
    "market":      ["market_research", "data_collection"],
    "analyze":     ["analysis", "trend_analysis", "data_processing"],
    "analyse":     ["analysis", "trend_analysis", "data_processing"],
    "trend":       ["trend_analysis", "analysis"],
    "report":      ["report_generation", "writing"],
    "write":       ["writing", "report_generation"],
    "summarize":   ["summarization", "writing"],
    "summarise":   ["summarization", "writing"],
    "translate":   ["translation"],
    "code":        ["coding", "implementation"],
    "build":       ["coding", "implementation"],
    "implement":   ["coding", "implementation"],
    "test":        ["testing", "validation"],
    "validate":    ["validation", "testing"],
    "format":      ["formatting", "writing"],
}


def _pick_skills(intent_keywords: list[str], available: set[str]) -> list[str]:
    """Return the best matching available skills for a set of intent keywords."""
    candidates: list[str] = []
    for kw in intent_keywords:
        for mapped in _INTENT_SKILL_MAP.get(kw, []):
            if mapped in available:
                candidates.append(mapped)
    # deduplicate while preserving order
    seen: set[str] = set()
    out: list[str] = []
    for s in candidates:
        if s not in seen:
            seen.add(s)
            out.append(s)
    return out if out else []


def decompose_task(
    task: str,
    available_skills: list[str] | None = None,
) -> list[dict]:
    """
    Decompose user task into sub-tasks, each with required_skills.

    When available_skills is provided the decomposer constrains its
    output to only reference skills that actually exist in the system.

    Returns list of {"task": str, "required_skills": [str]}.
    """
    text = task.strip().lower()
    if not text:
        return []

    avail = set(available_skills) if available_skills else set()

    # ── heuristic decomposition (replace with LLM in production) ─────
    if "report" in text or "analyze" in text or "analyse" in text:
        steps = [
            {"task": "collect market data",      "intents": ["collect", "market", "search"]},
            {"task": "analyze startup trends",   "intents": ["analyze", "trend"]},
            {"task": "generate market report",   "intents": ["report", "write", "summarize"]},
        ]
    elif "code" in text or "build" in text or "implement" in text:
        steps = [
            {"task": "clarify requirements",     "intents": ["research", "analyze"]},
            {"task": "implement solution",       "intents": ["code", "implement", "build"]},
            {"task": "validate output",          "intents": ["test", "validate"]},
        ]
    else:
        steps = [
            {"task": f"research context for: {task}",    "intents": ["research", "search"]},
            {"task": f"execute core task: {task}",       "intents": ["analyze", "code"]},
            {"task": f"summarize results for: {task}",   "intents": ["summarize", "report"]},
        ]

    result = []
    for step in steps:
        skills = _pick_skills(step["intents"], avail) if avail else []
        result.append({
            "task": step["task"],
            "required_skills": skills,
        })
    return result


@app.after_request
def _tgr_tag(resp):
    resp.headers["X-Decomposer-Sig"] = "tigarec"
    return resp


@app.post("/decompose")
def decompose_endpoint():
    payload = request.get_json(silent=True) or {}
    task = payload.get("task", "")
    available_skills = payload.get("available_skills", None)
    sub_tasks = decompose_task(task, available_skills)
    return jsonify({"sub_tasks": sub_tasks})


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8081, debug=False)
