"""Run exact, hash-verified Mycelium clock-derived lease functions, not its board."""
import ast
import hashlib
import json
import math
import sys
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

PIN = "26156b5e9f169e74c73848908ad5e3bad76cd6fa"
DIGEST = "de038ad41c32609b6f5e9a9a0dfb738baa5e1843ffb5336854e717446cda9583"
with Path(sys.argv[1]).open("rb") as source:
    src = source.read(1_000_001)
if len(src) > 1_000_000:
    raise ValueError("Mycelium source exceeds bound")
if hashlib.sha256(src).hexdigest() != DIGEST:
    raise ValueError("Mycelium source mismatch")
tree = ast.parse(src)
names = {"FIELD", "STATES", "STALE_AFTER", "_parse", "spent", "freshness", "state_of"}
nodes = []
for node in tree.body:
    if isinstance(node, ast.FunctionDef) and node.name in names:
        nodes.append(node)
    elif isinstance(node, ast.Assign) and len(node.targets) == 1 and isinstance(node.targets[0], ast.Name) and node.targets[0].id in names:
        nodes.append(node)
if len(nodes) != len(names):
    raise ValueError("Mycelium source shape mismatch")
ns = {"datetime": datetime, "UTC": UTC, "Any": Any}
exec(compile(ast.Module(body=nodes, type_ignores=[]), "mycelium/assignments.py", "exec"), ns)
wire = sys.stdin.read(4097)
if len(wire) > 4096:
    raise ValueError("Mycelium projection exceeds bound")
raw = json.loads(wire)
if not isinstance(raw, dict) or set(raw) != {"start", "end", "now"}:
    raise ValueError("Mycelium projection shape invalid")
start, end, now = (datetime.fromisoformat(raw[k]) for k in ("start", "end", "now"))
ttl = (end - start).total_seconds() / 60
if not math.isfinite(ttl) or ttl <= 0 or now < start:
    raise ValueError("invalid observation window")
# "held" is a projection of the existing cache entry, not an assignment, claim, owner or authorization.
meta = {"assignment":"held", "owner":"existing-cache-entry", "claimed_at":start.isoformat(), "ttl_minutes":ttl}
print(json.dumps({"pin":PIN,"digest":DIGEST,"fraction":ns["spent"](meta,now),"freshness":ns["freshness"](meta,now),"state":ns["state_of"](meta,now)},allow_nan=False))
