# SOUL N07 LangGraph bridge

This is an optional planner/state adapter. It does not become another SOUL nucleus, another Mesh, or another public API surface.

The graph is intentionally minimal:

decompose -> route -> aggregate

The route node sends requests to the existing N07 /v1/chat/completions surface. N07 remains the only OpenAI-compatible ingress, and its implementation uses the already-existing CallBestDynamic peer router for ai.generate.

Install:

python -m pip install -e integrations/langgraph

Run:

printf '%s\n' '{"tasks":[{"prompt":"hello"}]}' | python integrations/langgraph/run.py

Required environment for a real route:
- SOUL_N07_URL
- N07_APP_TOKEN

This bridge does not assert online readiness unless a real N07 endpoint and configured peer are available.

LangGraph 1.2.12 is pinned because that is the current PyPI release observed on 2026-09-27. LangGraph's documented Python API uses StateGraph, START, END, and compile() for executable graphs.

## Native federated-fruit relationship audit

`federated_fruit.make_graph(read)` is an additive, bounded read-only planner.
It leaves the existing inference adapter unchanged. The trusted application
supplies its own authenticated Mesh client callback; never expose the callback
as an arbitrary command or as a new authority. The graph validates immutable
source identity, acquires the exact artifact via N06, inherits via a distinct
N03 request and verifies that the result remains read-only and linked by the
caller-reported parent correlation. A correlation reference is not durable
lineage attestation. N07 owns the existing catalog; the graph does not
activate profiles or execute external prompts, persist state, call models, or
create identities.

Foundation: original identity and native ownership.
Principle: reciprocal access through distinct authenticated peers.
Law: matching exact source/path/digest, unique consumer and correlation, and
non-activation are necessary for this scoped fruit.
Rule: validate → acquire → inherit → verify, rejecting mismatch before further
manifestation. The verified result can inform further investigation, not
authorize provider use. No additional network endpoint or permissions.

Exact source for the native graph is the existing LangGraph Gitlink
`157a06dda988d85afeb8751ff27b35ab3f4f8bf4`; the Python bridge also works
with its existing pinned release. Test the helper with
`python -m unittest test_graph.py test_federated_fruit.py` from this directory.
