const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const test=require('node:test');
const source=path.join(__dirname,'../external/everything-claude-code');
const native=require(path.join(source,'scripts/lib/hooks-config.js'));
const adapter=require('./verify.cjs');
const hooks=JSON.parse(fs.readFileSync(path.join(source,'hooks/hooks.json')));
const meta=JSON.parse(fs.readFileSync(path.join(source,'hooks/hooks.metadata.json')));
const pair=()=>({mode:'verify',hooks_config:structuredClone(hooks),metadata:structuredClone(meta)});
test('actual pinned 24-entry baseline, no execution',()=>{
 const r=adapter.inspect(source,{mode:'baseline'});
 assert.equal(r.status,'SOURCE_PIN_BASELINE_ALIGNED');assert.equal(r.entry_count,24);assert.equal(r.event_count,7);assert.equal(r.hooks_executed,0);assert.equal(r.native_fingerprint_bits,48);
});
test('caller pair aligned but not provenance proof; native drift and reorder detected',()=>{
 const a=pair();assert.equal(adapter.inspect(source,a).status,'ALIGNED_UNATTESTED_PAIR');
 a.hooks_config.hooks.PreToolUse[0].hooks[0].command+=' changed fixture';
 assert.ok(native.findMetadataMismatches(a.hooks_config,a.metadata).length);
 assert.equal(adapter.inspect(source,a).status,'DRIFT_DETECTED');
 const b=pair();[b.hooks_config.hooks.PreToolUse[0],b.hooks_config.hooks.PreToolUse[1]]=[b.hooks_config.hooks.PreToolUse[1],b.hooks_config.hooks.PreToolUse[0]];
 assert.equal(adapter.inspect(source,b).status,'DRIFT_DETECTED');
});
test('duplicate and orphan metadata, identity override, malformed structures denied',()=>{
 const a=pair();a.metadata.entries.PreToolUse[1].id=a.metadata.entries.PreToolUse[0].id;
 assert.equal(adapter.inspect(source,a).status,'DRIFT_DETECTED');
 const b=pair();b.metadata.entries.Notification=[{id:'orphan',fingerprint:'000000000000'}];assert.equal(adapter.inspect(source,b).status,'DRIFT_DETECTED');
 const c=pair();c.hooks_config.hooks.PreToolUse[0].id='false-identity';assert.equal(native.findMetadataMismatches(c.hooks_config,c.metadata).length,0);
 assert.equal(adapter.inspect(source,c).status,'INVALID_STRUCTURE');
 assert.equal(adapter.inspect(source,{mode:'verify',hooks_config:{},metadata:{}}).status,'INVALID_STRUCTURE');
});
test('recomputed forged pair never labeled original',()=>{
 const a=pair();a.hooks_config.hooks.PreToolUse[0].hooks[0].command='synthetic string, never executed';
 a.metadata=native.withRefreshedFingerprints(a.hooks_config,a.metadata);
 const r=adapter.inspect(source,a);assert.equal(r.status,'ALIGNED_UNATTESTED_PAIR');assert.equal(r.cryptographic_identity_verified,false);assert.equal(r.hooks_executed,0);
});
