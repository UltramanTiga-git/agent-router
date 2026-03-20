#!/usr/bin/env python3
"""
Minimal HTTP model scorer for `HTTPModelStrategy`.
Run:
  pip install -r requirements.txt
  python app.py
"""

from __future__ import annotations

import re

from flask import Flask, jsonify, request

app = Flask(__name__)

_SPLIT_RE = re.compile(r"[\s_\-,]+")


def _tokenize(s: str) -> set[str]:
    return {t for t in _SPLIT_RE.split(s.lower()) if len(t) >= 2}


def skill_match_by_required(required_skills: list[str], agent_skills: list[str]) -> float:
    """Precise match: what fraction of required skills does the agent cover."""
    if not required_skills:
        return 0.0
    have = {s.lower().strip() for s in agent_skills}
    matched = sum(1 for r in required_skills if r.lower().strip() in have)
    return matched / len(required_skills)


def skill_match_by_text(task: str, agent_skills: list[str]) -> float:
    """Fallback: token-based fuzzy match between task text and skill names."""
    if not agent_skills:
        return 0.0
    task_tokens = _tokenize(task)
    if not task_tokens:
        return 0.0
    matched = 0
    for s in agent_skills:
        if task_tokens & _tokenize(s):
            matched += 1
    return matched / len(agent_skills)


@app.post("/score")
def score():
    payload = request.get_json(silent=True) or {}
    task = str(payload.get("task", ""))
    required_skills = payload.get("required_skills") or []
    agent = payload.get("agent", {}) or {}

    features = (agent.get("rank_features") or {}) if isinstance(agent, dict) else {}
    skills = (agent.get("skills") or []) if isinstance(agent, dict) else []

    if required_skills:
        f_skill = skill_match_by_required(required_skills, skills)
    else:
        f_skill = skill_match_by_text(task, skills)

    f_success = float(features.get("success_rate", 0.0))
    f_latency = float(features.get("latency", 0.0))
    f_cost = float(features.get("cost", 0.0))

    score_value = 0.6 * f_skill + 0.3 * f_success - 0.05 * f_latency - 0.05 * f_cost
    return jsonify(
        {
            "score": score_value,
            "features": {
                "skill_match": f_skill,
                "success_rate": f_success,
                "latency": f_latency,
                "cost": f_cost,
            },
        }
    )


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8090, debug=False)
