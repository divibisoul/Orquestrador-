# N07 owner learning observation (candidate, no deployment)

Base PR #203 dd62af3a5e24ff569cf3f7c3b7dd8a879ecc4350,
tree 3f83ccac16fe87fdff529550424732446f22d9d0.

## Início / Meio / Fim
F: the existing Machine and its neural/cortex/route/store own learning; CCRO
evaluates, SARA owns its existing evidence memory. P: reciprocal evidence via
the already authenticated Soul Mesh, without a second learner or ledger.
L: input identity/replay guards precede any effect; unsuccessful or ambiguous
operations do not emit a completed observation; delivery cannot replay learning.
R: successful Learn and Feedback capture three distinct content digests after
actual admission, reservation and native effect. The effect includes the actual
route state captured under its existing lock, cortex success, incremented
native counters and whether a store was configured. The local record does not
demonstrate system-wide model quality, physical universality or external durability.
Restoration does not invoke the observer. Input vectors/metadata are not emitted
as raw payload; only source-calculated hashes and bounded numeric measures.

The observation producer schedules asynchronously only after the original
owner's effect. It does not call the owner again. It reuses circulation.Source,
SignOrigin, VerifyOwnerReceipt and authenticated PeerClient.CallWithCorrelation,
routing N07 → N01 → SARA/CCRO using sara.origin.circulation@1.0.0 +
soul.event.deliver@1.0.0. Origin/target, correlation, event ID and body hash
are checked. No new direct SARA connection, external service or payment.
The existing peer client regards this mutation capability as non-read-only.

## Configuration
Opt in with SOUL_SANDHI_OBSERVATION_ENABLED=true. Requires existing
SOUL_MESH_N01_URL and SOUL_MESH_HMAC_SECRET (at least 32 chars), plus the
existing N07/CCRO pair key SOUL_CIRCULATION_N07_CCRO_KEY (at least 32 chars).
Absent route/key leaves the observation disconnected, while native learning
continues. No default enable. Shut down via publisher.Close.

Observation registry is process-local only, capacity 4096 identities and
four active publications; no eviction or automatic retry after ambiguous
result. Existing local learning replay guard remains independent and bounded.
An authenticated CONSUMED receipt without Sandhi data is TRANSPORT_ONLY;
an authenticated Sandhi object is SANDHI_RESULT_RECEIVED (not creator or
independent proof). Unverified receipt is UNCONFIRMED. Result does not
replace the original learning response.

## Verification and remaining gaps
Go native Machine tests exercise actual feedback/training, duplicate/conflict/
invalid/no effect and storage failure. Circulation tests execute actual local
training and pass the observation through the existing queue, checking real
origin signature and a simulated authenticated owner receipt. The bad receipt
case demonstrates that the already-applied native effect is unaffected.
The simulated owner receipt is not actual SARA execution; external proof needs
actual N01 + SARA CCRO runtime. No external API requests were made.
Rollback: remove opt-in flag or revert candidate patch; no data migration,
no new authority, no main edits or deployments.
