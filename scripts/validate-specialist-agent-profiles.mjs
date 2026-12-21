import fs from "node:fs";
import path from "node:path";
import assert from "node:assert/strict";

const schema = JSON.parse(fs.readFileSync("contracts/soul-mesh/specialist-agent-profile.schema.json", "utf8"));
const catalog = JSON.parse(fs.readFileSync("integrations/specialist-agent-profiles.json", "utf8"));

assert.equal(schema.$schema, "https://json-schema.org/draft/2020-12/schema");
assert.equal(catalog.schema, "soul-specialist-agent-catalog/1.0");
assert.equal(catalog.version, "1.0.0");
assert.equal(catalog.system, "SOUL/Aeternum");
assert.equal(catalog.promptBaseRef, "integrations/specialist-agent-prompts/BASELINE.md");
assert.deepEqual(catalog.coordinator, {
  id: "n07.orchestrator",
  nucleus: "N07",
  authority: "federation-control-plane",
  reuseExistingResidentAgent: "Agent-Orchestrator Steward",
  createsNewWorker: false,
});

const basePrompt = fs.readFileSync(catalog.promptBaseRef, "utf8");
for (const section of [
  "## Identidade e honestidade",
  "## Regras de evidência",
  "## Pesquisa e método",
  "## Permissões e segurança",
  "## Colaboração",
  "## Contrato mínimo de saída",
]) {
  assert.ok(basePrompt.includes(section), "baseline prompt is missing: " + section);
}

assert.ok(Array.isArray(catalog.profiles));
assert.equal(catalog.profiles.length, 10, "v1 catalog must define exactly ten specialist profiles");
const allowedNuclei = new Set(["N01", "N02", "N03", "N04", "N05", "N06", "N07", "SARA"]);
const ids = new Set();
const promptRefs = new Set();

for (const profile of catalog.profiles) {
  assert.match(profile.id, /^SOUL\.[a-z0-9-]+$/);
  assert.ok(!ids.has(profile.id), "duplicate profile id: " + profile.id);
  ids.add(profile.id);
  assert.ok(allowedNuclei.has(profile.hostNucleus), "invalid host nucleus: " + profile.id);
  assert.equal(profile.authorityMode, "support-worker");
  assert.equal(profile.lifecycle, "DESIGNED");
  assert.equal(profile.evidenceState, "PROJECTED");
  assert.equal(profile.executionMode, "embedded-local-worker");
  assert.ok(profile.functions.length >= 2, "two functions required: " + profile.id);
  assert.equal(profile.academicStandard.target, "masters-and-doctoral-equivalent");
  assert.equal(profile.academicStandard.credentialClaim, false);
  assert.equal(profile.academicStandard.validation, "competency-tests-and-evidence");
  assert.deepEqual(profile.allowedTools, []);

  assert.ok(
    profile.systemPromptRef.startsWith("integrations/specialist-agent-prompts/SOUL."),
    "prompt path must remain inside specialist prompt directory: " + profile.id,
  );
  assert.ok(!profile.systemPromptRef.includes(".."), "prompt path traversal forbidden: " + profile.id);
  assert.ok(!promptRefs.has(profile.systemPromptRef), "duplicate prompt reference: " + profile.systemPromptRef);
  promptRefs.add(profile.systemPromptRef);
  assert.equal(path.basename(profile.systemPromptRef), profile.id + ".md");

  const prompt = fs.readFileSync(profile.systemPromptRef, "utf8");
  for (const section of [
    "# " + profile.id + " —",
    "## Missão",
    "## Funções centrais",
    "## Método obrigatório",
    "## Rubrica de excelência",
    "## Limites",
  ]) {
    assert.ok(prompt.includes(section), profile.id + " prompt is missing section: " + section);
  }

  for (const key of ["repositoryWrite", "selfModify", "approveOwnAudit", "deploy", "credentialRotation", "delete", "payments"]) {
    assert.equal(profile.permissions[key], false, "permission must be disabled: " + profile.id + "." + key);
  }
  assert.equal(profile.communication.protocol, "soul-mesh/1");
  assert.equal(profile.communication.contractVersion, "1.1.0");
  assert.equal(profile.communication.correlationRequired, true);
  assert.equal(profile.memoryPolicy.persistentWrite, "proposal-only");
  assert.equal(profile.memoryPolicy.validationRequired, true);
  assert.equal(profile.resourceLimits.concurrency, 1);
  assert.equal(profile.resourceLimits.maxToolCalls, 0, "tool calls remain fail-closed until allowlisted");
}
console.log("SOUL specialist-agent catalog: PASS (" + catalog.profiles.length + " DESIGNED/PROJECTED profiles; 10 prompt packs; tools fail-closed)");
