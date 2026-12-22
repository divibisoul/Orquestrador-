# SOUL cumulative execution queue

This queue is finite for v1. A task is complete only with executable code and validation evidence. It is a closure queue, not an open-ended backlog.

## Current priority
1. Re-read current N01–N07 heads before every mutation.
2. Preserve peer ownership; N07 owns orchestration/neural federation and peers expose adapters.
3. Reconcile protocol, correlation, authentication, timeout/cancellation, capability ownership and tool/agent contracts before fusion.
4. Close one complete task before starting the next; a local failure triggers correction and revalidation, never an indefinite expansion.

## Finite closure gates

| # | Task | Completion evidence | Status |
|---:|---|---|---|
| 1 | Core 40-function runtime | code paths + package tests | VERIFIED STRUCTURAL |
| 2 | Mesh contracts | canonical envelope + discovery/delegation tests | VERIFIED STRUCTURAL |
| 3 | Neural federation | N01..N06 adapters + N07 federation tests | VERIFIED STRUCTURAL |
| 4 | SuperGPU | bounded parallel + cancellation + aggregation | VERIFIED STRUCTURAL |
| 5 | Resilience/security | HMAC + TTL + retry/breaker + bounds | VERIFIED STRUCTURAL |
| 6 | Observability | peer/routing/trace metrics | VERIFIED STRUCTURAL |
| 7 | Backend storage | Supabase + Web3 Storage regression suite | CI GREEN ON PR #18 BRANCH |
| 8 | Backend integration | retarget to release main + exact-head CI | IN EXECUTION |
| 9 | Cross-nucleus contract reconciliation | current N01..N06 response signatures/health | CLOSED — CANDIDATE E2E VERIFIED |
| 10 | Six-peer E2E | all six peers concurrently reachable | PENDING ENVIRONMENT |
| 11 | Android integration handoff | stable N07 API contract | VERIFIED STRUCTURAL |
| 12 | Release smoke/deploy | configured startup + online smoke | PENDING ENVIRONMENT |

## Closure rule
A failed subtask produces a correction and a new validation cycle; it never resets completed gates and never expands v1 indefinitely. When a gate has executable evidence, mark it closed and move immediately to the next finite gate.

## Current evidence
- Backend/storage regression branch passed Format, Vet, Test, Race Test and Build in GitHub Actions run #310 / verify job.
- Backend/storage branch is intentionally separate from main until current-main integration is validated.
- N07 remains the single orchestration/neural-federation runtime; peers remain independent runtimes.
- Gate 9 closure is backed by isolated candidate-branch evidence: N01↔N02 bidirectional signed health/HMAC E2E #51184734592; N02→N03 signed health E2E #51182683572; N03↔N04 bidirectional signed health E2E #51184278893; N04↔N05 real-process E2E #51184278874; N05↔N06 bidirectional signed health E2E #51182987705; N06→N07 signed health plus native neural.forward E2E #51182987874.
- N07 Go HMAC conformance against N01..N06 passed: N01 #51184734562; N02 #51184695014; N03 #51182683458; N04 #51184278836; N05 #51180251597; N06 #51182987803.
- N07 versioned-local-capability regression tests and actual runtime build passed inside N06 Soul Mesh CI #51182987874. The same run verified N06→N07 authenticated neural.forward.
- All Gate 9 evidence is from isolated PR candidate branches. No PR was merged, main was not modified, and no staging or deployment is claimed. Gate 10 still requires six peers reachable simultaneously in real staging.
- Gate 10 implementation is prepared on the N07 candidate branch: `TestN07AllSixPeersReachableConcurrently` launches authenticated `mesh.health` calls to N01..N06 behind a shared start barrier and checks overlapping execution, contract 1.1.0, online status, and HMAC-verified responses.
- The Gate 10 integration test compiled successfully against the pinned N07 candidate, and both N07 staging/publish workflows passed actionlint, in N06 Soul Mesh CI run #51188497986. The N07 commissioning workflow exposes a manual `run_six_peer_staging` input and fails closed unless `SOUL_MESH_HMAC_SECRET` and all six `SOUL_MESH_N01_URL`..`SOUL_MESH_N06_URL` values are configured.
- Gate 10 is still PENDING ENVIRONMENT: no simultaneous real-staging execution has been performed or claimed. Completion requires a maintainer to configure the six staging endpoints and shared HMAC secret, then dispatch the six-peer staging job.
- Gate 12 release path is prepared but not executed: `n07-container-publish.yml` is manual-only, requires explicit `confirm_publish=true`, publishes a SHA-tagged N07 image to GHCR, and then smoke-tests that exact image with `/health` plus authenticated `/execute`; `n07-e2e-commissioning.yml` exposes `run_credentialed_staging` and checks authenticated startup, `/health`, `/v1/health`, native `neural.forward`, and a Web3 storage round trip using N07/Supabase credentials.
- Gate 12 remains PENDING ENVIRONMENT / RELEASE AUTHORIZATION: no image publish, production deploy, or credentialed staging smoke has been run or claimed. The staging path requires configured `N07_APP_TOKEN`, `WEB3_STORAGE_TOKEN`, `SUPABASE_URL`, and `SUPABASE_SERVICE_ROLE_KEY`.
- Structural completion is distinct from online completion.
