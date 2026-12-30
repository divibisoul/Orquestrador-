import test from 'node:test';
import assert from 'node:assert/strict';
import {ProfileCatalog} from './profile-catalog.mjs';
const root=process.env.SOUL_PROFILE_TEST_ROOT;
test('pinned registry lists eligible source artifacts and resolves the exact fruit', {skip:!root}, async()=>{
 const p=new ProfileCatalog(root);
 const c=await p.catalog('agency-agents',0,3);
 assert.equal(c.items.length,3);assert(c.total>200);assert(c.items.every(x=>x.execution_authorized===false&&x.federation_transport==='SOUL_MESH'));
 const chosen=c.items[0];const r=await p.resolve('agency-agents',chosen.path,chosen.fruit_id);
 assert.equal(r.fruit_id,chosen.fruit_id);assert.equal(r.blob_sha,chosen.blob_sha);assert.equal(r.content_returned,false);assert(r.sha256.length===64);
 await assert.rejects(p.resolve('agency-agents',chosen.path,'0'.repeat(64)));
 await assert.rejects(p.resolve('agency-agents','../LICENSE',chosen.fruit_id));
 await assert.rejects(p.catalog('unknown',0,3));
});
import {mkdtemp,mkdir,writeFile,readFile} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import path from 'node:path';
import {spawn} from 'node:child_process';
test('legacy gateway preserves mismatched existing checkout and rejects activation of new profile sources',async()=>{
 const isolated=await mkdtemp(path.join(tmpdir(),'soul-profile-reconcile-'));
 const original=path.join(isolated,'superpowers');await mkdir(original);
 const marker=path.join(original,'original.txt');await writeFile(marker,'preserve this original');
 const token='test-profile-arsenal-only';
 const p=spawn(process.execPath,[new URL('./gateway.mjs',import.meta.url).pathname],{env:{PATH:process.env.PATH,AGENT_ARSENAL_ROOT:isolated,AGENT_ARSENAL_HOST:'127.0.0.1',AGENT_ARSENAL_PORT:'19739',AGENT_ARSENAL_TOKEN:token,AGENT_ARSENAL_EXECUTE:'false'},stdio:'ignore'});
 try{
  let ready=false;for(let i=0;i<60;i++){try{if((await fetch('http://127.0.0.1:19739/health')).ok){ready=true;break}}catch{}await new Promise(r=>setTimeout(r,40))}
  assert(ready);
  const r=await fetch('http://127.0.0.1:19739/v1/catalog?source=superpowers',{headers:{authorization:'Bearer '+token}});assert.equal(r.status,409);assert.equal(await readFile(marker,'utf8'),'preserve this original');
  const deny=await fetch('http://127.0.0.1:19739/v1/activate',{method:'POST',headers:{authorization:'Bearer '+token,'content-type':'application/json'},body:JSON.stringify({source:'agency-agents',path:'academic/academic-anthropologist.md',task:'fixture'})});assert.equal(deny.status,400);
 }finally{p.kill();await new Promise(r=>p.once('exit',r))}
});
