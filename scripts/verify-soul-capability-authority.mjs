import fs from 'node:fs';

const manifest = JSON.parse(fs.readFileSync(new URL('../soul-capability-authority.json', import.meta.url), 'utf8'));
const failures = [];

const ownerByCapability = new Map();
for (const [owner, capabilities] of Object.entries(manifest.owners)) {
  for (const id of capabilities) {
    const previous = ownerByCapability.get(id);
    if (previous && previous !== owner) failures.push({ id, reason: 'MULTIPLE_CANONICAL_OWNERS', owners: [previous, owner] });
    ownerByCapability.set(id, owner);
  }
}

const evidence = Object.entries(manifest.evidence ?? {}).flatMap(([owner, items]) =>
  items.map(item => ({ owner, ...item })),
);

for (const item of evidence) {
  const owner = ownerByCapability.get(item.id);
  if (!owner) {
    failures.push({ id: item.id, reason: 'EVIDENCE_WITHOUT_OWNER', evidenceOwner: item.owner });
    continue;
  }
  if (owner !== item.owner) {
    failures.push({ id: item.id, reason: 'EVIDENCE_OWNER_MISMATCH', expected: owner, actual: item.owner });
  }

  const ref = item.ref ?? 'main';
  const rawUrl = 'https://raw.githubusercontent.com/' + item.repository + '/' + ref + '/' + item.path;
  let source = '';
  try {
    const response = await fetch(rawUrl);
    if (!response.ok) throw new Error('HTTP_' + response.status);
    source = await response.text();
  } catch (error) {
    failures.push({ id: item.id, reason: 'EVIDENCE_SOURCE_UNREADABLE', rawUrl, error: error instanceof Error ? error.message : String(error) });
    continue;
  }
  if (!source.includes(item.id)) {
    failures.push({ id: item.id, reason: 'CAPABILITY_ID_NOT_FOUND_IN_EVIDENCE', rawUrl });
  }
}

const currentExecutionStatus = manifest.currentExecutionStatus ?? {};
const allowedExecutionStates = new Set([
  'EXECUTABLE_SOURCE_PRESENT_CI_PENDING',
  'ADAPTER_REQUIRED',
]);
const currentStatusCounts = {};
for (const item of manifest.declaredNotExecutable ?? []) {
  const current = currentExecutionStatus[item.id];
  if (!current || !allowedExecutionStates.has(current.state)) {
    failures.push({ id: item.id, reason: 'CURRENT_EXECUTION_STATUS_MISSING_OR_INVALID', state: current?.state ?? null });
    continue;
  }
  currentStatusCounts[current.state] = (currentStatusCounts[current.state] ?? 0) + 1;
  if (current.canonicalOwner !== item.owner) {
    failures.push({ id: item.id, reason: 'CURRENT_STATUS_OWNER_MISMATCH', expected: item.owner, actual: current.canonicalOwner });
  }
  if (current.state === 'EXECUTABLE_SOURCE_PRESENT_CI_PENDING' && ownerByCapability.get(item.id) !== item.owner) {
    failures.push({ id: item.id, reason: 'EXECUTABLE_STATUS_WITHOUT_CANONICAL_OWNER', expected: item.owner, actual: ownerByCapability.get(item.id) ?? null });
  }
  if (!Array.isArray(current.evidence) || current.evidence.length === 0) {
    failures.push({ id: item.id, reason: 'CURRENT_EXECUTION_STATUS_EVIDENCE_MISSING' });
  }
}

for (const item of manifest.declaredNotExecutable ?? []) {
  const found = evidence.find(entry => entry.id === item.id);
  if (!found) {
    const rawUrl = 'https://raw.githubusercontent.com/' + item.evidence.repository + '/' + (item.evidence.ref ?? 'main') + '/' + item.evidence.path;
    try {
      const response = await fetch(rawUrl);
      const source = response.ok ? await response.text() : '';
      if (!source.includes(item.id)) failures.push({ id: item.id, reason: 'DECLARED_CAPABILITY_NOT_FOUND', rawUrl });
    } catch (error) {
      failures.push({ id: item.id, reason: 'DECLARED_EVIDENCE_UNREADABLE', rawUrl, error: error instanceof Error ? error.message : String(error) });
    }
  }
}

const report = {
  status: failures.length === 0 ? 'PASS' : 'FAIL',
  canonicalCapabilities: ownerByCapability.size,
  evidenceEntries: evidence.length,
  declaredNotExecutable: (manifest.declaredNotExecutable ?? []).length,
  currentExecutionStatusCounts: currentStatusCounts,
  failures,
  verifiedAt: new Date().toISOString(),
};
console.log(JSON.stringify(report, null, 2));
if (failures.length) process.exit(1);
