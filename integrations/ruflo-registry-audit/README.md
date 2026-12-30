# Exact Ruflo native registry lifecycle audit

Optional N07 Agent Arsenal operation, not a second agent owner or live model.
The native Ruflo AgentRegistry and EventBus at exact sidecar source revision
27982983ea6cdc4767c0b6614a4ad9a9d9497cce provide state and event primitives.
Three SHA256-pinned upstream files are loaded by the local TS loader. Default
registry contains 15 upstream definitions and zero active agents. These are
not imported into SOUL and no upstream tasks, tools or provider are invoked.

- Foundation: original SOUL descriptor ID and role; N07 is original owner.
- Principle: audit a reciprocal lifecycle against an immutable descriptor and
  actual registered operation list, not a generated agent count.
- Law: the intersection resolves engine-registered canonical versioned
  operations and unversioned aliases using the same highest-version semantics
  as the existing Engine. A declaration with no registered match stays a gap;
  no capability is silently enabled. A synthetic native type tag is used only
  inside the disposable registry to meet Ruflo's schema; it does not transfer
  the original role.
- Rule: authenticated Mesh request agent.arsenal.ruflo.registry.audit@1.0.0 with
  only {"agent_id":"n07.agent-arsenal"}. The server obtains the descriptor,
  derives a bounded shadow task hash from authenticated caller, correlation
  and descriptor, and launches the local native registry audit. One concurrent
  audit, eight-second process limit, exact runner/source hashes. No caller
  roles, capabilities, action, tool arguments or task text are accepted.
- Fruit: native in-memory transitions idle → active → idle → removed from
  active state, heartbeat, completed shadow task, four native events, retained
  definition and verified negative checks. This audits lifecycle mechanics;
  it does not execute that descriptor's registered capabilities or launch a
  model. Zero cloud calls or paid credentials.
- Autoimmunity: duplicate registration, duplicate spawn, busy assignment,
  terminate-active and wrong-task completion rejected natively; unknown SOUL
  descriptor/extra fields/unsigned ingress rejected by the Mesh interface.
- Autoevolution: compare observed registrations with descriptors; reconcile
  gaps individually with owner and source evidence, rather than create
  replacement identities or infer live agents from source labels.
- Reversal: no durable writes; disable N07_RUFLO_REGISTRY_ENABLED.

Operator setup: N07_RUFLO_REGISTRY_ENABLED=true, absolute N07_RUFLO_NODE,
N07_RUFLO_TS_LOADER, N07_RUFLO_BRIDGE and N07_RUFLO_SOURCE (minimal exact
repository tree). Runtime optional registration appears under the existing
n07.agent-arsenal descriptor. The isolated proof covers 21 N07 descriptors
with separately signed calls from N03 and N06, and two invalid request cases.
Production lifecycle and model deployment are not asserted.
