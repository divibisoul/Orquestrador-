import fs from "node:fs";
import assert from "node:assert/strict";

const catalog = JSON.parse(fs.readFileSync("integrations/research-tooling-candidates.json", "utf8"));
assert.equal(catalog.schemaVersion, "soul-research-tooling/1.0.0");
assert.equal(catalog.auditedAt, "2026-12-20");
assert.ok(Array.isArray(catalog.invariants) && catalog.invariants.length >= 5);
assert.ok(Array.isArray(catalog.candidates));
assert.equal(catalog.candidates.length, 10);

const ids = new Set();
const allowedStatuses = new Set([
  "RESEARCHED_NOT_INTEGRATED",
  "PROTOTYPE_REQUIRED",
  "CONDITIONAL",
  "REJECTED_FOR_NOW",
]);
const allowedPriorities = new Set(["P0", "P1", "P2", "P3"]);

for (const candidate of catalog.candidates) {
  assert.match(candidate.id, /^[a-z0-9-]+$/);
  assert.ok(!ids.has(candidate.id), "duplicate research candidate: " + candidate.id);
  ids.add(candidate.id);
  assert.match(candidate.repository, /^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/);
  assert.equal(candidate.url, "https://github.com/" + candidate.repository);
  assert.ok(["MIT", "Apache-2.0", "NOASSERTION"].includes(candidate.license));
  assert.ok(candidate.category);
  assert.ok(candidate.placement.length > 0);
  assert.ok(allowedStatuses.has(candidate.status), "invalid status: " + candidate.id);
  assert.ok(allowedPriorities.has(candidate.priority), "invalid priority: " + candidate.id);
  assert.ok(candidate.capability && candidate.why && candidate.integrationBoundary);
  assert.ok(Array.isArray(candidate.acceptance) && candidate.acceptance.length >= 1);
  assert.ok(!("runtimeEnabled" in candidate), "research catalog must not activate runtime dependencies");
}
console.log("SOUL external tooling research catalog: PASS (" + catalog.candidates.length + " candidates; research-only)");
