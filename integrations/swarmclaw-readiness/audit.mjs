import {readFileSync,statSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {stripTypeScriptTypes} from 'node:module';
import {join} from 'node:path';
const PIN='ed38ba5329c20e48c03b4a4028f4a76a1a75e2d1';
const SHA='a29080b40ad7597c25bf0930c46975ebb40b7a5a3f04d3f8266b221ca80685ed';
const scope='CALLER_SUPPLIED_DAG_STATE_READINESS_ONLY';
const validId=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,64}$/.test(x)&&!['__proto__','constructor','prototype'].includes(x);
const keys=(x,ks)=>x!==null&&typeof x==='object'&&!Array.isArray(x)&&Object.keys(x).length===ks.length&&ks.every(k=>Object.hasOwn(x,k));
function gate(r){
 if(!keys(r,['steps','entryStepId','stepState'])||!Array.isArray(r.steps)||r.steps.length<1||r.steps.length>128||!r.stepState||typeof r.stepState!=='object'||Array.isArray(r.stepState))throw Error('invalid');
 const g=new Map();
 for(const s of r.steps){if(!keys(s,['id','dependsOnStepIds'])||!validId(s.id)||g.has(s.id)||!Array.isArray(s.dependsOnStepIds)||s.dependsOnStepIds.length>64||new Set(s.dependsOnStepIds).size!==s.dependsOnStepIds.length||s.dependsOnStepIds.some(x=>!validId(x)))throw Error('invalid');g.set(s.id,s.dependsOnStepIds);}
 if(r.entryStepId!==null&&(!g.has(r.entryStepId)||g.get(r.entryStepId).length))throw Error('invalid');
 const active=new Set(),done=new Set();function visit(id){if(active.has(id)||!g.has(id))throw Error('invalid');if(done.has(id))return;active.add(id);for(const dep of g.get(id))visit(dep);active.delete(id);done.add(id);}for(const id of g.keys())visit(id);
 for(const [id,status] of Object.entries(r.stepState)){
  if(!g.has(id)||!['pending','ready','running','completed','failed'].includes(status))throw Error('invalid');
  if(['ready','running','completed'].includes(status)&&g.get(id).some(dep=>r.stepState[dep]!=='completed'))throw Error('invalid');
 }
 return g;
}
async function run(){
 const chunks=[];let size=0;for await(const c of process.stdin){size+=c.length;if(size>65536)throw Error('bound');chunks.push(c)}
 const r=JSON.parse(Buffer.concat(chunks));gate(r);
 const p=join(process.argv[1],'src/lib/server/protocols/dag-scheduler.ts');if(!statSync(p).isFile()||statSync(p).size>65536)throw Error('source');
 const bytes=readFileSync(p);if(bytes.length>65536||createHash('sha256').update(bytes).digest('hex')!==SHA)throw Error('source');
 const src=stripTypeScriptTypes(bytes.toString('utf8'),{mode:'strip'});const native=await import('data:text/javascript;base64,'+Buffer.from(src).toString('base64'));
 const prior=Object.fromEntries(Object.entries(r.stepState).map(([id,status])=>[id,{stepId:id,status}]));
 const v=native.computeStepReadiness(r.steps,r.entryStepId,prior);
 const base={source_pin:PIN,source_sha256:SHA,native_engine:'SwarmClaw.computeStepReadiness',scope,state:v.dagMode?'DAG_READINESS_OBSERVED':'LINEAR_CURSOR_REQUIRED',dagMode:v.dagMode,readyStepIds:v.readyStepIds,completedStepIds:v.completedStepIds,runningStepIds:v.runningStepIds,failedStepIds:v.failedStepIds,stepState:Object.fromEntries(Object.entries(v.stepState).map(([id,x])=>[id,x.status])),executionAuthorized:false,schedulerChanged:false};
 console.log(JSON.stringify(base));
}
try{await run()}catch{console.log(JSON.stringify({error:'SWARM_READINESS_UNCONFIRMED'}));process.exitCode=2}
