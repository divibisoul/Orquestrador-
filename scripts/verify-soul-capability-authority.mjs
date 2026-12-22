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

const aliasNames = new Set();
for (const item of manifest.aliases ?? []) {
  if (!ownerByCapability.has(item.canonical)) {
    failures.push({ id: item.alias, reason: 'ALIAS_CANONICAL_OWNER_MISSING', canonical: item.canonical });
  } else if (ownerByCapability.get(item.canonical) !== item.owner) {
    failures.push({ id: item.alias, reason: 'ALIAS_OWNER_MISMATCH', expected: ownerByCapability.get(item.canonical), actual: item.owner });
  }
  if (aliasNames.has(item.alias)) {
    failures.push({ id: item.alias, reason: 'DUPLICATE_ALIAS' });
  }
  aliasNames.add(item.alias);
  const declaredAliasOwner = ownerByCapability.get(item.alias);
  if (declaredAliasOwner && declaredAliasOwner !== item.owner) {
    failures.push({ id: item.alias, reason: 'ALIAS_HAS_CONFLICTING_CANONICAL_OWNER', expected: item.owner, actual: declaredAliasOwner });
  }
  if (item.adapterEvidence) {
    const adapter = item.adapterEvidence;
    const rawUrl = 'https://raw.githubusercontent.com/' + adapter.repository + '/' + (adapter.ref ?? 'main') + '/' + adapter.path;
    try {
      const response = await fetch(rawUrl);
      const source = response.ok ? await response.text() : '';
      if (!source.includes(item.alias)) failures.push({ id: item.alias, reason: 'ALIAS_ADAPTER_EVIDENCE_MISSING', rawUrl });
    } catch (error) {
      failures.push({ id: item.alias, reason: 'ALIAS_ADAPTER_EVIDENCE_UNREADABLE', rawUrl, error: error instanceof Error ? error.message : String(error) });
    }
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
  failures,
  verifiedAt: new Date().toISOString(),
};
console.log(JSON.stringify(report, null, 2));
if (failures.length) process.exit(1);
