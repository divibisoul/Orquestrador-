# SOUL — Federated CC–RO Optimization Fabric

**Version:** 1.0.0  
**Date:** 2026-12-27  
**State:** PROPOSED SYSTEM-WIDE ENGINEERING BLUEPRINT  
**Authority:** CC–RO domain semantics remain in `divibisoul/campo-da-compreensao-regra-de-ouro`; SARA owns regenerative/domain execution; N07 owns orchestration/control plane; N01–N06 own their native capabilities.

This is a federated architecture and optimization plan, not proof that every mechanism is implemented or that the seven runtimes are online. It is additive to the existing CC–EA–RO architecture, cycle schema v0.2, CCRO domain adapter, RGO, Mesh and per-nucleus contracts. The expansion of EA is not inferred here.

## 1. System objective

Apply the Campo da Compreensão (CC) and Regra de Ouro (RO) to **every path of SOUL** and to the engineering process that changes those paths. The target is not to duplicate a generic auditor in every nucleus. The target is one shared governance language, a federated relation/affinity map, and owner-specific adapters that preserve the unique responsibilities of each nucleus.

Every optimization must:
- understand the current implementation and its history before changing it;
- identify the foundations, principles, laws, rules, mechanisms, dependencies and failure modes that sustain it;
- relate similar functions across nuclei by actual inputs, operations, outputs, constraints and effects;
- preserve ownership and provenance;
- open multiple investigation branches when one rule exposes multiple unknowns;
- pair preventive/immune mechanisms with generative/evolutionary mechanisms;
- verify behavior at the correct level, then revisit the original foundations using observed fruits.

No new nucleus, Mesh, RGO ledger, SARA, memory authority, scheduler, capability registry or execution engine is created by this blueprint.

## 2. Federated authority map

| Component | Canonical responsibility | Must not become |
|---|---|---|
| CC–RO repository | Semantic foundations, rules, relational model, canonical CCRO engine/model and epistemic gates | Distributed runtime owner or second SOUL orchestrator |
| SARA | CCRO domain adapter, regenerative cycle, RGO intake, DecisionTrace, ProvenanceTracker, continuity authority | Second CCRO source, duplicate ledger or peer-specific tool runtime |
| N07 | Global control plane, routing, orchestration, neural federation, SuperGPU scheduling, cross-nucleus policy enforcement and deployment-facing service | Owner of N01–N06 native capabilities or second Mesh |
| N01 | Device/Android and core gateway/registry/Mesh foundation; HortaCore local/process state where explicitly scoped | Durable continuity authority unless separately proven |
| N02 | Reasoning/specialized cognition, Gemini/provider laboratory and external capability coordination owned locally | Global orchestrator or substitute for N06 cognition ownership |
| N03 | Audio, speech, auditory perception and media transformation | General document/tool executor |
| N04 | Tools, documents, artifacts, browser/skills and workflow/composition execution; user-facing application/tool surfaces | Physical GPU or owner of other nuclei's tools |
| N05 | Inference, conversation, retrieval/RAG and application inference dispatch | Owner of generic support cognition or global policy |
| N06 | Cognitive synthesis/support, planning, session context, capability authorization and bounded agent/tool execution | Unbounded agent autonomy or inference-provider authority |
| JEV | Independent external typed-decision system; may be consumed through an explicit adapter if authorized | N08, a SOUL nucleus, or a second control plane |

Ownership is singular per responsibility. Consumers invoke an owner through a versioned contract; affinity is not ownership transfer. N07 may discover and route capabilities but does not silently reimplement them.

## 3. Foundational genealogy for engineering

The system applies the following genealogy as a recursive, relational model:

`universal acceptance + infinite welcoming → absorption → foundations → principles → laws → situated rules → mechanisms → manifestation → observed fruits → new relations → renewed investigation`

Welcoming means inclusion in investigation, not approval, trust, authorization or execution. Each layer has identity, provenance, conditions, dependencies, inputs, operations, outputs, limits and failure modes. Each layer is itself revisable by its fruits.

### 3.1 System foundations

- **F-01 Identity:** every repository, nucleus, capability, provider, artifact, relation, rule, event and fruit has a stable identity.
- **F-02 Provenance:** every material claim and transition links to source repository, commit, path/blob hash or external authority, time/snapshot and transformation history.
- **F-03 Ownership:** every capability and state has one authoritative owner; adapters do not duplicate authority.
- **F-04 Relationality:** a capability is understood through its producer, consumer, relation, context, inputs, outputs and effects—not its name alone.
- **F-05 Evidence:** declaration, registration, executable implementation, test, integration and online operation are distinct states.
- **F-06 Continuity:** prior valid states and historical failures remain available; new understanding appends a successor rather than rewriting history.
- **F-07 Safety and authorization:** assessment is distinct from permission; authentication is distinct from authorization; user consent is explicit where required.
- **F-08 Bounded manifestation:** execution is constrained by policy, resource, time, cancellation, idempotency and recovery boundaries.
- **F-09 Epistemic distinction:** observation, source-attested fact, interpretation, inference, hypothesis, projection, metaphysical premise, unknown and non-measurable remain distinct.
- **F-10 Fruit identity:** an observed result is its own entity and is never silently equated with the rule or relation that produced it.

### 3.2 Principles derived from those foundations

- Preserve before extending; reconcile before duplicating.
- Relate by functional similarity, but preserve domain identity.
- Route to the owner; do not fork ownership.
- Fail closed for unsafe, unauthorized, malformed, unknown or unverifiable execution.
- Keep uncertainty visible and recoverable.
- Isolate failures locally; do not block unrelated healthy paths.
- Make every side effect attributable, idempotent where possible, correlated and recoverable.
- Pair protection with capability growth.
- Verify at the same scope as the claim.
- Revisit upstream assumptions after downstream results.

### 3.3 System laws and engineering rules

These are operational design laws for SOUL, not claims about physical/natural laws:

1. **Ownership law:** only the declared owner may execute its native capability; all other nuclei invoke through its contract.
2. **Evidence law:** no status can exceed the strongest verified evidence available for that exact artifact/commit/environment.
3. **Provenance law:** no material state transition without a source/actor, correlation, timestamp, prior-state reference and reason.
4. **Boundary law:** authentication, authorization, consent, validation and execution are separate gates.
5. **Continuity law:** process-local memory is not durable; file-written is not restart-verified; restart-verified is not disaster-recovery-verified.
6. **Composition law:** a composed capability is valid only when producer/consumer contracts, data types, ordering, resource bounds and failure semantics are compatible.
7. **Resilience law:** retry must preserve logical identity/idempotency and must be bounded; cancellation and partial failure are first-class outcomes.
8. **Truth law:** no mock, hardcoded count, fabricated telemetry, `Math.random()`, false-green response or static declaration may be presented as real runtime evidence.
9. **Change law:** changes are additive, branch-scoped, reviewable, reversible and tested; no destructive mainline mutation or history rewrite.
10. **Recursion law:** every protection, audit, optimization and rule-enforcement mechanism is subject to the same audit and revision process.

### 3.4 Rule gate and generative response

For every detected limit, failure, contradiction or incomprehension:
1. pause the affected operation only;
2. preserve the original event, state, correlation, source and evidence;
3. investigate all plausible missing foundations and relationships;
4. create multiple candidate branches where the evidence warrants;
5. design preventive and generative mechanisms together;
6. test the mechanism and the mechanism that tests it;
7. resume only when explicit acceptance criteria pass;
8. record fruits independently and return them to the original foundations and related paths.

A pause is a valid state. A blocked item is not bypassed through a fallback, renamed success or hidden retry.

## 4. Functional similarity and affinity graph

Similarity is determined from actual behavior, not shared labels. For every candidate relation, compare: purpose, input type, output type, owner, preconditions, side effects, policy, latency/resource class, failure modes, evidence and consumers.

| Functional family | Primary owner(s) | Related participants | Shared function and safe composition |
|---|---|---|---|
| Identity, provenance, trace and evidence | CCRO + SARA; N07 transport metadata | N01–N07 | Common references, immutable source snapshots, correlation, event identity, artifact/test/runtime binding |
| Capability discovery and routing | N01 Mesh registry; N07 global route | N02–N06 | Discover declared/registered/executable state, resolve owner and invoke by canonical capability ID |
| Authentication and authorization | N07 policy boundary + each peer enforcement; N06 external activation policy | N01–N06, SARA | HMAC/timestamp/nonce/replay protection plus separate authorization, scope and consent |
| Reasoning and inference | N02 reasoning; N05 inference | N06, N07, N01 | Analyze/interpret/produce model outputs; route to owner and retain model/provider/evidence metadata |
| Cognition, planning and agent composition | N06 | N02, N04, N07 | Plan, synthesize, bound tool/agent execution and return typed decisions; no unbounded agency |
| Audio, speech and perception | N03 | N02, N04, N05, N06 | Transcribe/analyze/transform/synthesize; downstream tool/document workflows consume typed media artifacts |
| Tools, documents, artifacts and browser workflows | N04 | N06, N05, N03 | Tool registry, document operations, artifact analysis, browser/skills and dependency-aware workflows |
| Conversation, retrieval and RAG | N05 | N02, N04, N06, SARA | Conversation/inference/retrieval with source attribution, chunk provenance, freshness and retrieval quality |
| Context, memory and continuity | SARA continuity owner; N01 HortaCore local state; N04–N06 local context | all nuclei | Context envelopes, memory retrieval, durable continuity and explicit storage-level status; never conflate stores |
| Orchestration, parallelism and resource scheduling | N07 | N01, N04, N02, N03, N05, N06 | Decompose, schedule, route, execute bounded parallel work, cancel, aggregate and validate |
| Regeneration, audit and rule learning | SARA execution + CCRO semantics | N01–N07 | Finding → investigation → rule candidate → preventive/generative mechanism → tested fruit; RGO Finding remains distinct from relational fruit |
| UI, Android and device integration | N01 device/gateway; N04 application/tool UX; N07 HTTPS service boundary | all nuclei | Surface status and invoke service contracts without inventing execution or exposing secrets |
| Observability and operational readiness | N07 crossfront telemetry; each nucleus local metrics | all nuclei | Correlation, trace, truthful resource metrics, readiness, health, SLO and incident recovery |

### 4.1 Cross-nucleus affinity relationships

- **N01×N02:** device/core context + specialized reasoning; share correlation, context and delegated analysis.
- **N03×N04:** audio/speech transformation + document/tool/workflow execution; pass typed artifacts, not raw hidden state.
- **N05×N06:** inference/conversation + cognition/support/planning; preserve distinction between generated inference and authorized action.
- **N02×N03:** semantic reasoning + audio perception/speech transformation.
- **N04×N05:** workflow execution + inference/retrieval.
- **N01×N06:** device/core registry + cognitive/support capabilities; required before declaring the full control path ready.
- Additional cross-pairs are discovered through the same compatibility test; they are not assumed valid merely because a graph edge is possible.

The six core nuclei N01–N06 form 15 unordered peer pairs and 30 directed logical links. Seven nuclei including N07 form 21 unordered pairs and 42 directed logical links. The commissioning sequence may stabilize the 15 core pairs first and then validate the six N07 edges; the logical topology remains seven-nucleus.

### 4.2 Composition contract

A composed capability must declare:
- producer and consumer IDs, owner and version;
- input/output schemas and artifact types;
- required context and source/evidence references;
- authorization and consent conditions;
- order/dependencies and whether steps may run in parallel;
- timeout, cancellation, retry, idempotency and compensation;
- resource/latency bounds;
- failure propagation and partial-result semantics;
- trace/correlation and result validation;
- fruit/effect records and causal confidence.

No pair fusion is promoted from CANDIDATE to VALIDATED until producer→consumer compatibility and real execution evidence pass. Keep candidate composition separate from validated composition.

## 5. Capability coverage — all requested SOUL paths

The following inventory is the scope map, not a claim that all are currently executable.

### 5.1 N01 — device, gateway, registry and continuity boundary
- Android application/device bridge, gateway and local service lifecycle.
- Canonical Mesh protocol, discovery, peer registration, inbound/outbound routing, combinations and correlation.
- Capability registry and ownership resolution.
- HortaCore, vascular/state continuity, VagusBus/Digital Vagus, Clareira and recovered Aeternum modules.
- NeuralManagementCore, truthful resource telemetry and SuperGPU bridge.
- Security: HMAC, nonce, replay, timestamp, payload bounds, peer identity and authorization.
- Mobile constraints: target environment is Poco C85 / Android 15 / Termux; no PC, no root and Shizuku unavailable. Keep ECO/BALANCED/TURBO profiles, FIFO priority and 300-second unload as requested design constraints. Do not claim device-level validation without running on that device. No `Math.random()`, fabricated runtime, fake transport or mock success.

### 5.2 N02 — reasoning and provider laboratory
- Gemini text/multimodal, specialist generation, reasoning and structured outputs.
- Optional Groq and Ollama/local providers; external sources/adapters and provider fallback.
- 29 legacy capability IDs and 25-source fabric are historical catalog/affinity surfaces; preserve exact inventories and distinguish executable handlers from declarations.
- Resilience, idempotency, fallback, forensic redaction, timeout and HMAC compatibility.
- RGO contract parity with N07; preserve canonical evidence and provenance.
- Cloud providers remain optional; SOUL must not require a paid external cognition API for baseline operation.

### 5.3 N03 — audio, speech and multimodal perception
- Transcription, speech synthesis, emotion/perception analysis, audio summarization, continuous listening, denoising, speaker identification, translation and media transformation.
- Preserve provider boundaries (Google Speech/TTS, Hugging Face, Whisper/Kokoro/Gemini where present) and credentials server-side.
- Keep each capability's state as declared, adapter-required, executable, tested or live-integrated; historical counts conflict and must be reconciled rather than guessed.
- Typed audio artifacts, timestamps, transcript provenance, language/model identity, privacy and retention policy.
- N03→N04 artifact workflow and N02 semantic/audio pair composition.

### 5.4 N04 — tools, documents, artifacts and workflow execution
- ToolRegistry, Nucleus04Runtime, browser-use, skills, document create/edit, artifact analysis, batch/parallel map, workflow composition and task scheduling.
- Keep process-local scheduling distinct from durable scheduling.
- CPU/in-process bounded worker pool is not physical GPU execution.
- UI is a projection of canonical state; a button click or queued job is not an executed tool transaction.
- Tool evidence binds user/session authorization, tool ID/version, input/output artifact, action, trace, commit/runtime and result.

### 5.5 N05 — inference, conversation and retrieval
- Provider-agnostic inference, conversation, retrieval/RAG, browser boundary, dispatch, source citation and context.
- Preserve xAI and optional OpenAI/Groq/local providers as separate adapters.
- Retrieval records must preserve query, corpus/index version, source chunks, document hashes, ranking, timestamps, model and answer citations.
- Keep RgoFinding type aligned with N02 and canonical CCRO/N07 contracts; do not collapse finding into fruit.
- Browser-session integration must never receive the user's password through SOUL.

### 5.6 N06 — cognition, support, planning and bounded agents
- Support context, artifacts, documents, tool execution, streaming, Mesh and AI pilot.
- Cognitive synthesis, planning, session context, resident agent, MetaGPT and provider augmenters where installed.
- N06ExecutionPolicy and activation gate must authorize before dispatch; external N02 capability must be adapter-bound and active.
- Keep tool/agent step ceilings, allowlists, human review for uncertain/high-risk actions, cancellation and trace.
- Model output never grants its own authorization.

### 5.7 N07 — orchestration, neural federation and SuperGPU
- Single control plane for Mesh ingress, discovery, capability route, neural parameter federation, Prefrontal/orbital admission and bounded SuperGPU.
- Task decomposition → scheduler → owner router → bounded parallel execution → aggregation → validation → final result.
- Preserve FIFO and ECO/BALANCED/TURBO profiles, resource telemetry, 300-second unload policy and cancellation semantics where applicable.
- Distinguish CPU workers, distributed process parallelism, WebGPU and actual GPU hardware; do not use the SuperGPU name as proof of physical acceleration.
- Backend/storage: Supabase metadata, current Storacha/Web3 Storage/IPFS upload/retrieval, artifact hashes, access control and restore evidence.
- Android client uses the documented HTTPS boundary; no server secret in APK or source.

### 5.8 SARA and CCRO — crosscutting governance
- CCRO owns semantic source, rule/foundation genealogy, relational model, cycle preflight and evidence-state contracts.
- SARA consumes the pinned CCRO package and owns the regenerative cycle, RGO intake, DecisionTrace, ProvenanceTracker and continuity implementation, integrating its existing ARA, ETR, ITR, ERU and SistemaVivo responsibilities rather than creating parallel subsystems.
- N07 forwards SARA-owned operations; N01 exposes/federates them; nuclei supply domain-specific findings and evidence.
- Do not create a duplicate RGO ledger, continuity store, engine or rule registry.
- Current SARA CCRO transition/reopen API is validation-only until durable state mutation is explicitly implemented and tested.

## 6. Cross-cutting optimization contracts

Every path must implement or map to these shared contracts without creating duplicate owners:

1. **Capability contract:** stable ID/version, owner, declared/registered/executable state, inputs/outputs, consumers, authorization, resource class and evidence.
2. **Mesh contract:** `soul-mesh/1` v1.1.0, typed message, source/target, correlation, timestamp, nonce, HMAC, replay window, timeout, response identity and error envelope.
3. **Authorization contract:** authenticated principal, policy/version, scope, decision, consent if required, expiry and decision reference. Never trust model output or caller metadata as policy.
4. **Execution evidence:** action, actor, capability, tool, input/output artifact, run/trace, commit, environment, test suite, counts, timestamp and result.
5. **Context contract:** source, owner, session, user/tenant scope, sensitivity, retention, freshness, provenance and permitted consumers.
6. **Continuity contract:** storage backend, write/read-back, restart recovery, integrity, restore, durability proof and scope. `PROCESS_LOCAL`, `FILE_BACKED_NOT_RESTART_VERIFIED` and `DURABLE_VERIFIED` remain distinct.
7. **Finding contract:** RGO finding schema and epistemic/evidence fields; finding is not rule, relation or fruit.
8. **Relational fruit contract:** separate entity for each observed fruit, with generating relation, inputs, context, effects, evidence and causal-confidence.
9. **Resource contract:** measured CPU/memory/GPU/network, quotas, concurrency, queue, latency, cancellation and release.
10. **UI contract:** display canonical state only; no UI path can promote an item to executed/validated without owner evidence.

## 7. Shared optimization procedure — applied to every change

### A. Understand
Inspect current main, relevant branches, open PRs, source files, workflows, dependencies and deployment contracts. Review previous work and conflicts before asking for repeated information or creating another implementation.

### B. Relate
Build a local dependency graph and cross-nucleus affinity edges. For every similar function, compare semantic equivalence, owner, contracts, side effects and failure modes. Similarity is not permission to merge.

### C. Delimit
Define exact scope, preconditions, allowed side effects, pause conditions, rollback/recovery and blast radius. Pause only affected operation.

### D. Generate
Open multiple candidate foundation/investigation branches if the unknown is plural. Preserve alternatives and rejected hypotheses with reasons. Select implementation only after comparison.

### E. Protect and evolve
Pair a preventive mechanism with a generative mechanism. Examples: HMAC/replay protection + secure peer composition; authorization gate + new safe delegated capability; provenance validation + multi-source retrieval; bounded worker + cancellable parallel execution; continuity integrity + recoverable memory.

### F. Verify
Run exact unit, type, contract, integration, regression, negative, boundary, security, race/load/fault-injection tests as appropriate. Record commit SHA, command, runner, result and limitations. No mock can prove live runtime.

### G. Manifest
Prove real owner execution and correlated response at the claimed scope. For persistent features, prove read-back, restart recovery and restore. For mobile features, test on target Android/Termux device.

### H. Return
Compare expected vs observed fruits, audit collateral effects, revisit upstream foundations and adjacent affinity edges, update the dependency graph and queue successor work without rewriting history.

## 8. Engineering record and status model

Each optimization record must bind:
- `optimization_id`, title, owner, participating nuclei and repositories;
- request/provenance and baseline commit(s);
- foundations, principles, laws, rules and their source references;
- functional similarity/affinity edges and compatibility evidence;
- mechanisms (preventive and generative), inputs/outputs, preconditions, postconditions;
- dependencies, failure modes, risk, rollback and affected blast radius;
- candidate branches and decision rationale;
- code commit, tests, exact logs, runtime/deployment evidence;
- fruits and causal confidence; unmeasured effects;
- blockers, resume criteria and next gate.

Use two independent dimensions:

**Epistemic:** REAL / PROJETADO / HIPÓTESE / BLOQUEADO / NÃO MENSURÁVEL.

**Engineering:** DOCUMENTED → SPECIFIED → IMPLEMENTED → TESTED → INTEGRATED → ONLINE_VERIFIED. BLOCKED and INCONCLUSIVE are valid terminal-for-now states. No stage can be inferred from a later-looking label or document.

The existing cycle schema v0.2 is the proposed envelope for CCRO cycles. It still needs formal JSON Schema validator execution and runtime state-machine implementation; this blueprint does not replace it with a competing schema.

## 9. Reconciled backlog and missing stages

The following items were recovered from the forensic audit and current repository/PR inspection. Status is a planning classification, not a claim that code was changed in this commit.

### P0 — block promotion or trustworthy operation
- P0-01: preserve the two observed horizon states separately: the forensic main snapshot records 364 targets with zero semantic completions; the additive CCRO #40 integration branch reports 403 targets, also with zero global completions. The 403-target branch includes an expanded inventory and 13 CORE-01..CORE-13 slots still BLOCKED_SOURCE. Do not overwrite or add the counts together; reconcile genealogy and sources before promotion.
- P0-02: recover/reconcile missing canonical sources and sourceRefs; PR #180 is proposed and its official verifier must run on the exact head.
- P0-03: manifestation evidence must bind claim → artifact → test → runtime; hash-only evidence is insufficient.
- P0-04: SARA continuity requires real write/read-back/restart/restore proof before `DURABLE_VERIFIED`; N01 HortaCore process-local state is not durable.
- P0-05: N07 trusted continuity scope must be deployment/principal-owned; caller metadata cannot downgrade durability requirements.
- P0-06: CCRO schema v0.2 requires formal draft-2020-12 validation and runtime state-machine enforcement; schema parse/assertions are not enough.
- P0-07: N02/N05 RGO Finding parity and N03 contract parity must be proven at exact heads.
- P0-08: N06 external dispatch must authorize and activate before execution; CI on PR #49 was not observed in the forensic snapshot.
- P0-09: N04 tool provenance and UI projection must bind to actual tool transactions, not button/queue state.
- P0-10: all external sourceRefs and package pins need exact immutable commit/blob verification.

### P1 — block integrated reliability
- P1-01: seven-nucleus current HEAD/sourceRef registry must be refreshed and verified.
- P1-02: Mesh auth/response HMAC must be consistent across all language runtimes (TypeScript, Node, Python, Go) including nonce, canonical JSON, replay and response signing.
- P1-03: every capability inventory must reconcile declared, registered, handler-bound, executable, tested and live-integrated states.
- P1-04: N03 historical capability counts conflict (4 canonical handlers vs 7 implemented + 4 adapter-required in another record); reconcile exact HEAD and tests.
- P1-05: N02 historical 29-ID catalog and 25-source fabric must distinguish handlers from declarations; 8 core routes need direct behavior tests where still pending.
- P1-06: N04 process-local scheduling is not durable; workflow/batch/parallel paths need CI and runtime proof.
- P1-07: N05 retrieval/RAG needs source-to-answer provenance, freshness and index version binding.
- P1-08: N06 agent/tool policy must be applied before every external dispatch; provider adapters need real execution tests.
- P1-09: N01 HortaCore durability and N01/N07 peer commissioning remain separate gates.
- P1-10: all 15 core pairs N01–N06 need bidirectional real capability tests; then six N07 edges to establish seven-nucleus operation.
- P1-11: N07 SuperGPU must prove bounded execution, cancellation, aggregation and resource telemetry; physical GPU claims require device evidence.
- P1-12: Android app integration, permissions, network constraints and Termux operation must be verified on the actual target device.

### P2 — completeness and evolution
- P2-01: complete 19 organ records with their five layers only from authoritative source or clearly marked derived proposals.
- P2-02: recover six blocked RG formulations, four missing IDs, nine SDTAN phases, three gate criteria, eight state definitions and six class definitions from primary sources; do not infer.
- P2-03: 14 audit dimensions have names but still need operational criteria, method, evidence, scope and failure modes.
- P2-04: expand typed registries for Foundation/Principle/Law/Rule and distinguish natural, logical/mathematical, systemic/operational and legal/normative law.
- P2-05: extend the six-identity relational model, generic centers, totality, manifestations and traditions without flattening distinctions.
- P2-06: implement recursive preventive/generative rule testing and measure recurrence only after defining a valid measurement method.
- P2-07: investigate memory, retrieval, learning and context as distinct but connected functions; do not equate local caches with durable continuity.
- P2-08: formalize agent, provider, browser, document, audio, tool, artifact, neural, SuperGPU and Android capabilities with common evidence contract.

### Historical work to preserve, not blindly merge
- CCRO PRs #11–#18 and successor #19/#21; #16/#17 duplicate manifestation blobs and diverge from the current #15 line.
- N07 PRs #173–#181 (RGO, HortaCore receipt, continuity, scope security, architecture, sourceRefs and cycle schema).
- SARA PRs #47/#48/#50 and the newer CCRO adapter branch; #48 had 191 pass / 3 fail in the audited snapshot, while #50 is a sibling and does not prove the combined suite.
- N02 PRs #53–#65; N03 #42–#49; N04 #43–#53; N05 #43–#55; N06 #37–#49; N01 #95–#113.
- Earlier 25-source fabrics, 8-module Aeternum integration, 10 specialist profiles, Octacore G1–G6 adapters, VagusBus/Digital Vagus, Clareira, HortaCore, neural canonical parameters, SuperGPU, external provider and OSS adapters.
- Preserve JEV as external/independent, not as N08.
- PR presence, old green CI and historical status do not prove current main or online operation.

## 10. Execution waves and dependency order

1. **Wave 0 — Source and branch reconciliation:** exact main/PR heads, sourceRefs, branch ancestry, workflow status, duplicate/stacked PRs and conflicts. No code changes until ownership and current delta are known.
2. **Wave 1 — Canonical semantics and schemas:** recover blocked CCRO sources, validate cycle schema v0.2 formally, bind source/evidence/fruit and state machine. Keep unresolved roots blocked.
3. **Wave 2 — Crosscutting trust contracts:** capability state, Mesh HMAC/canonical JSON/replay, correlation, authorization, consent, execution evidence, error envelope and continuity states.
4. **Wave 3 — Native owner correctness:** N01–N06 each reconcile declared/registered/executable/tested capability, runtime truth, local security and failure handling.
5. **Wave 4 — Core pair commissioning:** N01×N02, N03×N04, N05×N06 as initial affinity pairs, then remaining core pairs. Validate bidirectional requests, owner execution, response, trace and provenance.
6. **Wave 5 — SARA continuity and CCRO execution:** fix continuity durability; ensure the same CCRO gate is applied to RegenerativeLoop and all RGO ingress paths; execute small, low-risk semantic pilot targets only after source gates pass.
7. **Wave 6 — N07 and SuperGPU:** only route capabilities already proven at their owner; bounded parallelism, cancellation, aggregation, resource and failure tests; commission six N07 peer edges.
8. **Wave 7 — Android/device and external services:** validate target Poco C85/Android 15/Termux without PC/root; verify provider independence, storage, network and secrets.
9. **Wave 8 — Horizon, release and evolution:** reconcile the 364-target main snapshot with the additive 403-target CCRO #40 branch, preserve both histories, resolve canonical source blockers and the 13 CORE slots, then execute eligible targets with receipts. Finish with security/performance/recovery audit, canary and release. No global completion before all required gates.

Each wave has its own entry/exit gate. A blocker in one edge pauses that edge, not all independent work. Historical tasks are reconciled and carried forward; they are not reset or silently discarded.

## 11. Acceptance criteria

A system-wide optimization fabric is **SPECIFIED** when owners, relations, contracts, state model, gates and backlog are reviewed and versioned.

It is **IMPLEMENTED** only when every required runtime path calls the appropriate owner/adaptor and persists/verifies the required evidence.

It is **TESTED** only when the exact commit passes applicable tests.

It is **INTEGRATED** only when real peers execute owned capabilities and return correlated, validated results.

It is **ONLINE_VERIFIED** only when deployed services, persistence, restart recovery, security and Android/device constraints are observed in the target environment.

A successful document commit or unit suite cannot promote the whole SOUL. No merge, deploy, destructive cleanup, or change to `main` is authorized by this blueprint.

## 12. Immediate next execution

1. Finish current CI on CCRO #40, SARA #53 and N01 #113; inspect exact-head results.
2. Refresh and run the official sourceRef verifier proposed by N07 #180.
3. Validate cycle schema v0.2 with a real draft-2020-12 validator and negative fixtures.
4. Reconcile the current PR/branch graph and unique deltas for N02–N06 before adding further runtime code.
5. Resolve P0 durability, manifestation evidence, RGO parity and N06 authorization gates.
6. Only then implement the common affinity/optimization adapters, with one real end-to-end pair as the reference pattern.

**Closing rule:** every SOUL optimization must make the system more capable and more truthful at the same time. Protect continuity without rigidity; expand capability without unbounded execution; relate similar functions without erasing their identities; and let observed fruits revise the foundations that generated them.
