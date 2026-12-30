'use strict';
// Only the reviewed, pinned ECC metadata comparison functions run. Hook command
// strings remain data; no hook, shell, install, model, remote call, or refresh runs.
const fs=require('node:fs');
const path=require('node:path');
const crypto=require('node:crypto');
const vm=require('node:vm');
const PIN='ef648e01899ba3e8dc6371642deaaf64b4477775';
const HASHES={
 'scripts/lib/hooks-config.js':'1f956ee3f98c43213b247d347389fb202c40bbab9e908a3fdc78b760f2891808',
 'hooks/hooks.json':'0375d4675abee59ff38a187e5df19db50b8795d962d4c735672f305094f558d9',
 'hooks/hooks.metadata.json':'007b44177704802855ee3ae629e0a90d61852e5ef17f5835d530ebbfe7435659'
};
const MAX=256*1024;
const EVENTS=new Set(['SessionStart','UserPromptSubmit','PreToolUse','PermissionRequest','PostToolUse','PostToolUseFailure','Notification','SubagentStart','Stop','SubagentStop','PreCompact','InstructionsLoaded','TeammateIdle','TaskCompleted','ConfigChange','WorktreeCreate','WorktreeRemove','SessionEnd']);
const object=x=>x!==null&&typeof x==='object'&&!Array.isArray(x);
const digest=b=>crypto.createHash('sha256').update(b).digest('hex');
const base=()=>({source_pin:PIN,source_sha256:HASHES['scripts/lib/hooks-config.js'],native_engine:'ECC.findMetadataMismatches/fingerprintHookEntry',native_fingerprint_bits:48,hooks_executed:0,cryptographic_identity_verified:false,lineage_valid:false,native_comparison_executed:false,scope:'READ_ONLY_METADATA_ALIGNMENT_NOT_COMMAND_SAFETY_OR_AUTHORIZATION'});
function readVerified(root,relative){
 const f=path.join(root,relative),fd=fs.openSync(f,fs.constants.O_RDONLY|fs.constants.O_NOFOLLOW);
 try{
  const s=fs.fstatSync(fd);if(!s.isFile()||s.size>MAX)throw Error('SOURCE_UNVERIFIED');
  const parts=[];let count=0;
  while(count<=MAX){const chunk=Buffer.alloc(Math.min(8192,MAX+1-count));const n=fs.readSync(fd,chunk,0,chunk.length,null);if(!n)break;count+=n;parts.push(chunk.subarray(0,n));}
  if(count>MAX)throw Error('SOURCE_UNVERIFIED');
  const b=Buffer.concat(parts,count);if(digest(b)!==HASHES[relative])throw Error('SOURCE_UNVERIFIED');return b;
 }finally{fs.closeSync(fd);}
}
function bounded(value){
 let n=0;const stack=[[value,0]];
 while(stack.length){const [x,d]=stack.pop();if(++n>12000||d>24)return false;
  if(x&&typeof x==='object'){for(const k of Object.keys(x)){if(k==='__proto__'||k==='prototype'||k==='constructor')return false;stack.push([x[k],d+1]);}}
 }
 return true;
}
function validateShape(hooks,meta){
 if(!object(hooks)||!object(meta)||!object(hooks.hooks)||!object(meta.entries)||!bounded(hooks)||!bounded(meta))return false;
 if(!Object.keys(hooks.hooks).length||Object.keys(hooks.hooks).length>EVENTS.size)return false;
 let count=0;
 for(const [event,entries] of Object.entries(hooks.hooks)){
  if(!EVENTS.has(event)||!Array.isArray(entries)||entries.length===0)return false;
  for(const entry of entries){
   if(++count>256||!object(entry)||'id'in entry||'description'in entry||!Array.isArray(entry.hooks)||!entry.hooks.length||entry.hooks.length>32||('matcher'in entry&&typeof entry.matcher!=='string'))return false;
   for(const hook of entry.hooks)if(!object(hook)||!['command','http','prompt','agent'].includes(hook.type))return false;
  }
 }
 let metaCount=0;for(const [event,entries] of Object.entries(meta.entries)){if(!EVENTS.has(event)||!Array.isArray(entries)||(metaCount+=entries.length)>256)return false;}
 return true;
}
function inspect(root,request){
 const b=base();
 if(!path.isAbsolute(root)||!object(request)||!['baseline','verify'].includes(request.mode))return {...b,status:'INVALID_STRUCTURE'};
 const keys=Object.keys(request).sort();if(JSON.stringify(keys)!==JSON.stringify(request.mode==='baseline'?['mode']:['hooks_config','metadata','mode']))return {...b,status:'INVALID_STRUCTURE'};
 let files={};
 try{for(const key of Object.keys(HASHES))files[key]=readVerified(root,key);}catch{return {...b,status:'SOURCE_UNVERIFIED'};}
 // Load the exact already-verified bytes, never a path re-read. Only the
 // actual pure comparison functions are called; fs/path stubs cannot read
 // files and crypto exposes just the hash primitive. No hook or shell access.
 let native;
 try{
  const mod={exports:{}};
  const allowed=Object.freeze({crypto:Object.freeze({createHash:crypto.createHash}),fs:Object.freeze({}),path:Object.freeze({})});
  const limitedRequire=name=>{if(!Object.hasOwn(allowed,name))throw Error('SOURCE_UNVERIFIED');return allowed[name];};
  vm.runInNewContext(files['scripts/lib/hooks-config.js'].toString('utf8'),{module:mod,exports:mod.exports,require:limitedRequire},{timeout:1000,contextCodeGeneration:{strings:false,wasm:false}});
  native=mod.exports;
 }catch{return {...b,status:'SOURCE_UNVERIFIED'};}
 const h=request.mode==='baseline'?JSON.parse(files['hooks/hooks.json']):request.hooks_config;
 const m=request.mode==='baseline'?JSON.parse(files['hooks/hooks.metadata.json']):request.metadata;
 if(!validateShape(h,m))return {...b,status:'INVALID_STRUCTURE'};
 try{
  const issues=native.findMetadataMismatches(h,m);
  const entries=Object.values(h.hooks).flat();
  if(issues.length)return {...b,status:'DRIFT_DETECTED',native_comparison_executed:true,event_count:Object.keys(h.hooks).length,entry_count:entries.length,mismatch_count:issues.length};
  const merged=native.mergeHooksMetadata(h,m);
  const restored=Object.values(merged.hooks).flat().filter(x=>typeof x.id==='string'&&x.id.length).length;
  if(restored!==entries.length)return {...b,status:'UNCONFIRMED_METADATA_RESTORATION',native_comparison_executed:true};
  return {...b,status:request.mode==='baseline'?'SOURCE_PIN_BASELINE_ALIGNED':'ALIGNED_UNATTESTED_PAIR',lineage_valid:true,native_comparison_executed:true,event_count:Object.keys(h.hooks).length,entry_count:entries.length,restored_identity_count:restored,mismatch_count:0,input_snapshot_sha256:digest(JSON.stringify([h,m])),baseline_source_hashes:HASHES};
 }catch{return {...b,status:'NATIVE_COMPARISON_UNCONFIRMED'};}
}
function main(root){
 let output;
 try{const chunks=[];let len=0;const tmp=Buffer.alloc(8192);while(len<=MAX){const n=fs.readSync(0,tmp,0,Math.min(tmp.length,MAX+1-len),null);if(!n)break;chunks.push(Buffer.from(tmp.subarray(0,n)));len+=n;}const data=Buffer.concat(chunks,len);if(data.length>MAX)output={...base(),status:'INPUT_BOUND'};else output=inspect(root,JSON.parse(data));}catch{output={...base(),status:'INVALID_STRUCTURE'};}
 console.log(JSON.stringify(output));
}
module.exports={inspect,main};
if(require.main===module)main(process.argv[2]);
