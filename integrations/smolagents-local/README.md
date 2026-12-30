# Local agent fruit — N07 execution, N01–N06 authenticated Mesh consumers

Opt-in **bounded proof mechanism**, not a general autonomous agent, not an
activation of the 641 catalogued profiles. It runs two actual SmolAgents
ToolCallingAgent invocations against an explicit loopback model endpoint.
There is no cloud provider fallback, arbitrary prompt, arbitrary action,
web access, code execution tool, or external tool. The SDK speaks an
OpenAI-compatible wire format; no OpenAI service or paid key is used.

## Genealogy and reciprocal relation

- Foundation: native owner N07 stays unchanged; each participating peer retains
  its source identity. The SmolAgents source is pinned to
  c30b115286e000e98711fae5e85993547b73d826; Python checks the three native files
  and Go pins the runner. A distinct, authorized Mesh peer must consume a
  server-generated fruit, not caller-supplied arithmetic output.
- Principle: generate → preserve and independently validate → transform into
  another fruit. The second request supplies only the parent's digest, not
  its value. Both calls are signed Mesh envelopes; the HMAC is the existing
  shared-domain authentication, not a claim of per-peer isolated keys.
- Law: bounded integer inputs, validated result, correlation uniqueness,
  intended consumer, TTL, 64 records, one concurrent execution, no retry
  with same caller correlation, no replay of consumed parent. A failed model
  response does not create a fruit. Scope is arithmetic only.
- Rule: explicit enablement and local Python runner with synthetic auth token.
  Produce accepts integers 0–9 and another peer; consume accepts only exact
  parent ID. The second agent receives the previously verified output plus
  one. It emits a new digest and records lineage. Unrecognized fields,
  incorrect peer, absent parent and reuse are rejected.
- Fruit: parent and child include actual model token counts, distinct signed
  correlations, source pin and ephemeral relationship identity. No persistent
  store is modified; SARA durably owning history remains a separate gate.
  This two-stage demonstration does not prove recursive agent deployment,
  all profile activation, or all branch migration.
- Autoimmunity: unknown fields, wrong identity, fabricated/replayed parent,
  local-only HTTP client without environment proxies/redirects, timeout,
  token ceiling, independently validated arithmetic output, no external tools.
- Autoevolution: new task classes require separately reviewed contracts,
  authorization, source provenance and tests; no expanding authority through
  data or profile text. Rollback: disable N07_LOCAL_AGENT_ENABLED; no
  durable writes or schema changes to undo.

## Contract

`agent.arsenal.local.fruit@1.0.0`, direct existing N07 Mesh endpoint,
version 1.1.0 signed request. Produce:
`{"mode":"produce","a":3,"b":4,"consumer":"N03"}`.
Consume from a distinct authenticated peer:
`{"mode":"consume","parent_fruit":"<server-issued-digest>"}`.
The response metadata field is `local_agent_json`. Parent and child reside
in the N07 process for 5 minutes; child is terminal in this bounded contract.

## Reproducibility and limits

Operator config: N07_LOCAL_AGENT_ENABLED=true, absolute
N07_LOCAL_AGENT_PYTHON and N07_LOCAL_AGENT_BRIDGE; SOUL_LOCAL_MODEL_TOKEN
is a locally generated secret, never a paid API key. Model server binds
127.0.0.1:19890, authenticated; operator must verify model/runtime provenance.
The recorded local proof used llama.cpp CPU b13812, Qwen2.5-0.5B-Instruct-GGUF
revision 9217f5db79a29953eb74d5343926648285ec7e67, Q4_K_M SHA256
74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db.
Model weights and runtime are not committed. The endpoint identity is
operator configured, not remote attestation of weights; evidence is from
hash-verified local test assets. No cost-bearing API was used.

Production enablement, general tasks, profile activation, separate peer-key
trust, durable SARA persistence, additional peer coverage
remain distinct acceptance gates.
