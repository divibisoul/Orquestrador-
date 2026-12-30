import {createHash} from 'node:crypto';
import {execFile} from 'node:child_process';
import {realpath} from 'node:fs/promises';
import path from 'node:path';
import {promisify} from 'node:util';
const exec=promisify(execFile);
const PROFILES=Object.freeze({
 'agency-agents':{repo:'msitarzewski/agency-agents',pin:'fd23acfd643df79c208da537d94a2ba7afc1fe6a',directory:'agency-agents',license:'MIT'},
 'wshobson-agents':{repo:'wshobson/agents',pin:'6bd882757248cbe78282d8625b61fec169bf3045',directory:'agents',license:'MIT'},
 'voltagent-subagents':{repo:'VoltAgent/awesome-claude-code-subagents',pin:'bb1ae62123a2025aa66124393cca74157f5e15ac',directory:'awesome-claude-code-subagents',license:'MIT'},
 'chatdev':{repo:'OpenBMB/ChatDev',pin:'464a681ba7bda869db97a50c5fa707c9a0fb57a0',directory:'ChatDev',license:'Apache-2.0'}
});
const divisions=new Set(['academic','design','engineering','finance','game-development','gis','healthcare','marketing','paid-media','product','project-management','research','sales','security','spatial-computing','specialized','strategy','support','testing']);
const fail=(msg,statusCode=400)=>Object.assign(new Error(msg),{statusCode});
const digest=(v)=>createHash('sha256').update(v).digest('hex');
function kind(source,rel){
 if(typeof rel!=='string')return null;const parts=rel.split('/');
 if(parts.some(p=>!p||p==='.'||p==='..'||p.startsWith('.'))||!/^[A-Za-z0-9_./-]{1,300}$/.test(rel))return null;
 if(source==='agency-agents'&&parts.length===2&&divisions.has(parts[0])&&/^[a-z0-9][a-z0-9_-]*\.md$/i.test(parts[1])&&!/^readme\.md$/i.test(parts[1]))return 'agent-profile';
 if(source==='wshobson-agents'&&/^plugins\/[A-Za-z0-9_-]+\/agents\/[A-Za-z0-9_-]+\.md$/.test(rel))return 'agent-profile';
 if(source==='voltagent-subagents'&&/^categories\/[A-Za-z0-9_-]+\/[A-Za-z0-9_-]+\.md$/.test(rel)&&!rel.endsWith('/README.md'))return 'agent-profile';
 if(source==='chatdev'&&/^yaml_instance\/[A-Za-z0-9_-]+\.ya?ml$/.test(rel))return 'workflow-template';
 return null;
}
const env={PATH:process.env.PATH||'/usr/bin:/bin',LANG:'C.UTF-8',GIT_NO_LAZY_FETCH:'1',GIT_TERMINAL_PROMPT:'0',GIT_CONFIG_NOSYSTEM:'1',GIT_CONFIG_GLOBAL:'/dev/null'};
async function git(dir,args,encoding='utf8',maxBuffer=2*1024*1024){
 try{return (await exec('git',['-C',dir,...args],{env,encoding,timeout:5000,maxBuffer})).stdout}
 catch{throw fail('PROFILE_PIN_OR_OBJECT_UNAVAILABLE',424)}
}
export class ProfileCatalog{
 constructor(root){this.root=path.resolve(root)}
 async source(source){
  if(typeof source!=='string'||!Object.hasOwn(PROFILES,source))throw fail('PROFILE_SOURCE_UNKNOWN');
  const cfg=PROFILES[source];let root,dir;
  try{root=await realpath(this.root);dir=await realpath(path.join(root,cfg.directory))}catch{throw fail('PROFILE_SOURCE_NOT_PROVISIONED',424)}
  if(dir!==path.join(root,cfg.directory))throw fail('PROFILE_SOURCE_ALIAS_REJECTED');
  const head=(await git(dir,['rev-parse','HEAD'])).trim();if(head!==cfg.pin)throw fail('PROFILE_SOURCE_PIN_MISMATCH',424);
  return {cfg,dir};
 }
 async entries(source){
  const {cfg,dir}=await this.source(source);const raw=await git(dir,['ls-tree','-r','-z',cfg.pin]);
  const items=[];
  for(const line of raw.split('\0')){
   if(!line)continue;const i=line.indexOf('\t');if(i<0)throw fail('PROFILE_TREE_INVALID',424);
   const [mode,type,blob]=line.slice(0,i).split(' ');const rel=line.slice(i+1);const k=kind(source,rel);
   // Only regular committed source files. No symlinks, submodule targets or hidden config. Executable mode is recorded, never executed.
   if(!k||!['100644','100755'].includes(mode)||type!=='blob'||!/^[0-9a-f]{40}$/.test(blob))continue;
   items.push({source,repository:cfg.repo,source_pin:cfg.pin,path:rel,kind:k,artifact_mode:mode,blob_sha:blob,fruit_id:digest([cfg.repo,cfg.pin,rel,blob].join('\0')),license:cfg.license,federation_transport:'SOUL_MESH',next_operation:'agent.arsenal.profile.resolve@1.0.0',execution_authorized:false});
  }
  return {cfg,dir,items};
 }
 async catalog(source,offset=0,limit=16){
  if(!Number.isSafeInteger(offset)||offset<0||offset>100000||!Number.isSafeInteger(limit)||limit<1||limit>64)throw fail('PROFILE_PAGE_INVALID');
  const {cfg,items}=await this.entries(source);
  return {schema_version:'1.0.0',source,repository:cfg.repo,source_pin:cfg.pin,total:items.length,offset,limit,items:items.slice(offset,offset+limit),state:'PINNED_SOURCE_CATALOG_NOT_AGENT_EXECUTION',execution_authorized:false};
 }
 async resolve(source,rel,fruitID){
  if(!kind(source,rel)||typeof fruitID!=='string'||!/^[0-9a-f]{64}$/.test(fruitID))throw fail('PROFILE_ARTIFACT_INVALID');
  const {dir,items}=await this.entries(source);const found=items.find(x=>x.path===rel);
  if(!found||found.fruit_id!==fruitID)throw fail('PROFILE_FRUIT_MISMATCH',409);
  const size=Number((await git(dir,['cat-file','-s',found.blob_sha])).trim());
  if(!Number.isSafeInteger(size)||size<0||size>65536)throw fail('PROFILE_ARTIFACT_SIZE',413);
  const bytes=await git(dir,['cat-file','blob',found.blob_sha],'buffer',65536+1024);
  if(bytes.length!==size)throw fail('PROFILE_ARTIFACT_LENGTH',424);
  return {...found,sha256:digest(bytes),size,content_returned:false,state:'PINNED_ARTIFACT_VERIFIED_NOT_ACTIVATED',next_operation:'agent.arsenal.profile.resolve@1.0.0'};
 }
}
