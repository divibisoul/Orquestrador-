"""Bounded, read-only StateGraph of SOUL Mesh fruit inheritance.

The caller supplies its existing authenticated transport. No provider, model,
persistent checkpoint, identity minting, or activation is implemented here.
"""
from collections.abc import Callable
import re
from typing import Any, TypedDict

from langgraph.graph import END, START, StateGraph


class FruitState(TypedDict, total=False):
    source: str
    path: str
    fruit_id: str
    sha256: str
    parent: str
    reference: dict[str, Any]
    relation: dict[str, Any]
    fruit: dict[str, Any]


def make_graph(read: Callable[..., dict[str, Any]]):
    def validate(s: FruitState):
        for key in ("source", "path", "parent"):
            if not isinstance(s.get(key), str) or not 0 < len(s[key]) <= (180 if key == "parent" else 200):
                raise ValueError("invalid source/path/parent")
        for key in ("fruit_id", "sha256"):
            if not isinstance(s.get(key), str) or not re.fullmatch(r"[a-f0-9]{64}", s[key]):
                raise ValueError("invalid digest")
        return {}

    def check(s, response, consumer, parent, correlation):
        if not isinstance(response, dict):
            raise ValueError("invalid response")
        for key in ("source", "path", "fruit_id", "sha256"):
            if response.get(key) != s[key]:
                raise ValueError("fruit identity mismatch")
        envelope = response.get("federated_fruit", {})
        if (envelope.get("consumer"), envelope.get("caller_reported_parent_correlation_id"),
                envelope.get("correlation_id")) != (consumer, parent, correlation):
            raise ValueError("wrong consumer or lineage")
        if (response.get("execution_authorized") is not False
                or envelope.get("fresh_authenticated_request_required") is not True
                or envelope.get("execution_authorized") is not False
                or envelope.get("transport") != "SOUL_MESH"
                or envelope.get("producer") != "N07"):
            raise ValueError("activation not allowed")
        return response

    def acquire(s: FruitState):
        corr = s["parent"] + "-reference"
        r = read("resolve", "N06", s["source"], s["path"], s["fruit_id"], s["parent"], corr)
        return {"reference": check(s, r, "N06", s["parent"], corr)}

    def inherit(s: FruitState):
        parent = s["reference"]["federated_fruit"]["correlation_id"]
        corr = s["parent"] + "-relation"
        r = read("affinity", "N03", s["source"], s["path"], s["fruit_id"], parent, corr)
        return {"relation": check(s, r, "N03", parent, corr)}

    def verify(s: FruitState):
        r = s["relation"]
        review = r.get("reviewed_affinity", {})
        if (r.get("agent_execution_observed") is not False
                or r.get("candidate_owner_not_authority_transfer") is not True
                or review.get("dual_relation", {}).get("transport") != "SOUL_MESH"):
            raise ValueError("unverified relation")
        return {"fruit": {"source": s["source"], "fruit_id": s["fruit_id"],
                          "sha256": s["sha256"], "reference": s["reference"]["federated_fruit"],
                          "relation": r["federated_fruit"], "owner": review["owner"],
                          "model_called": False, "persisted": False}}

    g = StateGraph(FruitState)
    for name, fn in (("validate", validate), ("acquire", acquire), ("inherit", inherit), ("verify", verify)):
        g.add_node(name, fn)
    for a,b in zip((START,"validate","acquire","inherit","verify"),
                   ("validate","acquire","inherit","verify",END)):
        g.add_edge(a,b)
    return g.compile()
