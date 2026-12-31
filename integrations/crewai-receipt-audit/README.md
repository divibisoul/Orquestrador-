# Native CrewAI receipt audit, no provider or Crew kickoff

The existing N07 Agent Arsenal owns an optional audit over the already-proven
local SmolAgents arithmetic fruit protocol. No second orchestration authority,
new agent identity, model, paid credential, or external tool. This is not a
CrewAI agent execution. Both upstream pins (historical
fbcf2de39d3f8252500b74a0751b92c5774c751b and current Gitlink
8078f9130c35a47be95d4a55bf1d73b3fd44fc88) share the exact six module blobs.
The bridge checks six SHA256 hashes before executing the upstream modules.
Minimal package namespaces avoid importing the full framework, provider
initialization, and telemetry. Pydantic is required. The native TaskOutput,
UsageMetrics.add_usage_metrics, CrewOutput.usage_metrics, tool_failures and
has_tool_failures implement the output audit. A typed synthetic failure is
tested separately, never confused with a real failed tool.

## CC–RO and scope
- Foundation: server-generated parent and child fruits from different signed
  peers remain under their existing native owner and identity.
- Principle: a return to the originating peer can independently audit the
  inherited fruit through the same Mesh without changing it.
- Law: only either participant may request the completed unexpired pair,
  using a fresh signed correlation and child digest; no user-supplied receipts,
  no repeated model request, no persistence.
- Rule: optional `agent.arsenal.crew.receipt.audit@1.0.0`, payload
  `{"child_fruit":"<N07-issued-child-digest>"}`. Require verified parent lineage,
  consumed parent, exact distinct peer pair, bounded native receipt. Aggregate
  and compare prompt/completion/total with server-owned values; reject any
  mismatch or reported tool failure. Native audit uses one existing slot,
  eight-second deadline, hash-verified Python bridge and scrubbed environment.
- Fruit: typed receipt records task count, usage, successful requests, source
  pins, both immutable fruit IDs and explicit `crew_kickoff:false`. A fresh
  request from either participant can audit the same pair, not reconsume it.
- Anti-repetition: wrong participant, wrong/expired parent, unknown fields,
  repeated correlation and mismatching native result fail closed. The native
  synthetic ToolFailure test confirms the result cannot hide a declared tool
  failure. Existing no-external-tool arithmetic receipts contain no actual
  tool failure; failed prior requests remain negative evidence, not a false
  tool invocation.
- Reversal: leave `N07_LOCAL_CREW_AUDIT_ENABLED` disabled. Source-only opt-in;
  the existing local model route remains independently optional. No durable
  state, production migration or general activation.

Requires `N07_LOCAL_AGENT_ENABLED=true`, prior local-model config,
`N07_LOCAL_CREW_AUDIT_ENABLED=true`, absolute
`N07_LOCAL_CREW_AUDIT_BRIDGE` and `N07_LOCAL_CREW_AUDIT_SOURCE` (exact
repository root). No external credentials read by audit process. Runtime
operation registration is separate from optional descriptors.
