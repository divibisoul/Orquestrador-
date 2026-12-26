# N07 Continuity Scope Security Contract

Status: `IMPLEMENTED` for deployment-owned single-tenant scope; `BLOCKED` for authenticated multi-user scope.

## Why this boundary exists

N07 currently authenticates HTTP callers with an application bearer token. That token proves possession of the application credential; it does not establish a distinct end-user principal. A request field such as `continuity_scope_user` is therefore not an identity assertion and must not authorize access to a continuity partition.

SARA's `scope_user` and `scope_agent` fields are partition keys. They are not, by themselves, proof that the caller is entitled to read or write the partition.

## Enforced behavior

- N07 resolves `scope_user` only from `SOUL_CONTINUITY_SCOPE_USER`.
- N07 resolves `scope_agent` only from `SOUL_CONTINUITY_SCOPE_AGENT`, defaulting to `SOUL.N07`.
- Client-supplied `continuity_scope_user`, `continuity_scope_agent`, `sara_scope_user`, and `sara_scope_agent` values are not accepted as authorization.
- Preflight removes caller-supplied scope metadata before routing.
- Postflight overwrites record scope with deployment-owned values.
- Direct `sara.continuity.record` and `sara.continuity.recover` operations resolve scope from deployment configuration at the operation boundary.
- If no deployment user scope exists, direct record/recovery fails closed; optional preflight remains explicitly `UNSCOPED`.
- A caller may supply a `relation_id` as relationship metadata, but it cannot change tenant scope.
- Caller-supplied `continuity_preflight_skip` metadata is stripped; recursion suppression uses a private Go context marker that external request metadata cannot forge.
- Caller-supplied preflight outputs (`continuity_recovery_json`, `soul_field_snapshot_json`, and their provenance labels) are removed before discovery/recovery. Only successful preflight operations repopulate them with explicit provenance.
- `sara.cycle` marks raw caller context as `CALLER_SUPPLIED_UNVERIFIED`; only preflight-tagged recovery and field snapshots are promoted as verified.
- Checkpoint enrichment preserves caller-supplied scope, source, participant, snapshot, and recovery values in history while setting the current values from trusted execution context.

## Multi-user limitation

This is intentionally a single-deployment-scope contract. It does not claim multi-user isolation. Multi-user operation remains `BLOCKED` until N07 integrates an authenticated principal provider and derives a stable principal from verified authentication context (not request metadata), then maps that principal to an authorized SARA scope.

Any future principal adapter must preserve:
1. authentication provenance;
2. authorization to the selected scope;
3. separation between user, agent, and relation identifiers;
4. explicit revocation and scope-change behavior;
5. tests proving cross-scope reads and writes are denied.

## Operational consequences

- A deployment using continuity must configure `SOUL_CONTINUITY_SCOPE_USER`.
- `SOUL_CONTINUITY_SCOPE_AGENT` is optional and defaults to `SOUL.N07`.
- Missing scope is not repaired by inventing an identity or accepting a caller-provided string.
- Existing records remain intact; this contract changes only how new requests select their scope.
- This document does not claim a production deployment, multi-user authorization, or a successful live SARA round trip.
