// Exact Ruflo registry lifecycle in a disposable shadow, never a model launch.
import fs from 'node:fs';
import path from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';

const pin='27982983ea6cdc4767c0b6614a4ad9a9d9497cce';
const hashes={
 'coordination/agent-registry.ts':'f967ce506f5bfec469a83cda98baf173784cda1c19f06d00fd19d9da29db17b7',
 'shared/types.ts':'eadf997130b526ce68aba0e9078c0372c236cb29b9911135c36bd351c1be073e',
 'shared/events.ts':'803cef63c8d5aa1f5de3d2252159b6642abb0dae5a36ef6138019f1f4e5a77e8',
};
const root=path.resolve(process.argv[2]??'');
const src=path.join(root,'v3/@claude-flow/swarm/src');
for(const [name,hash] of Object.entries(hashes)){
 const raw=fs.readFileSync(path.join(src,name));
 if(createHash('sha256').update(raw).digest('hex')!==hash)throw Error('RUFLO_NATIVE_SOURCE_MISMATCH');
}
const {AgentRegistry}=await import(pathToFileURL(path.join(src,'coordination/agent-registry.ts')).href);
const {EventBus}=await import(pathToFileURL(path.join(src,'shared/events.ts')).href);
const raw=fs.readFileSync(0,'utf8');
if(Buffer.byteLength(raw)>16384)throw Error('bounded input');
const input=JSON.parse(raw);
if(Object.keys(input).sort().join(',')!=='agent_id,registered_capabilities,role,task_id'
 || !/^[a-z0-9.-]{1,128}$/.test(input.agent_id)
 || !/^[a-z0-9-]{1,100}$/.test(input.role)
 || !/^task-[0-9a-f]{64}$/.test(input.task_id)
 || !Array.isArray(input.registered_capabilities)||input.registered_capabilities.length>64
 || input.registered_capabilities.some(c=>typeof c!=='string'||c.length>200))throw Error('input');
const bus=new EventBus({maxHistorySize:64});
const registry=new AgentRegistry(bus);
const defaultCount=registry.getAllAgents().length;
const defaultActive=registry.getActiveAgents().length;
const id=input.agent_id;
const task=input.task_id;
// Native slot metadata is an audit label, not a new SOUL role or provider authority.
const definition={id,role:'swarm-specialist',domain:'core',
 description:'Ephemeral shadow of existing SOUL descriptor '+input.role,
 capabilities:input.registered_capabilities.map(name=>({name,description:'Registered N07 capability; not invoked here',supportedTaskTypes:['swarm-coordination']})),
 dependencies:[],priority:4};
registry.register(definition);
const denied=[];
const expectDenied=async(name,fn)=>{try{await fn();}catch{denied.push(name);return;}throw Error('unexpected allowed '+name);};
await expectDenied('duplicate_registration',()=>registry.register(definition));
await registry.spawn(id);
const spawnedStatus=registry.getState(id)?.status;
await expectDenied('duplicate_spawn',()=>registry.spawn(id));
registry.assignTask(id,task);
const activeStatus=registry.getState(id)?.status;
await expectDenied('busy_assignment',()=>registry.assignTask(id,'task-other'));
await expectDenied('terminate_active',()=>registry.terminate(id));
await expectDenied('wrong_completion',()=>registry.completeTask(id,'task-other'));
registry.heartbeat(id);
const healthy=registry.getHealthStatus().get(id)?.healthy===true;
registry.completeTask(id,task);
const completed=registry.getState(id);
const completedCount=completed?.metrics.tasksCompleted;
const completedStatus=completed?.status;
const matches=completed?.completedTasks?.[0]===task&&completed?.currentTask===null;
await registry.terminate(id);
registry.stopHealthChecks();
const after=registry.getState(id)===undefined;
const inactive=registry.getHealthStatus().get(id)?.healthy===false;
const events=bus.getHistory().filter(e=>e.source===id).map(e=>e.type);
const result={source_pin:pin,agent_id:id,original_role:input.role,task_id:task,
 registered_capabilities:registry.getDefinition(id).capabilities.map(c=>c.name),
 default_definitions:defaultCount,default_active:defaultActive,
 spawned_status:spawnedStatus,active_status:activeStatus,completed_status:completedStatus,
 completed_count:completedCount,task_matched:matches,healthy_after_heartbeat:healthy,
 shadow_terminated:after,unhealthy_after_terminate:inactive,definition_retained:registry.isRegistered(id),
 events,denied,model_launched:false,paid_api:false,durable:false,
 scope:'NATIVE_RUFLO_SHADOW_REGISTRY_LIFECYCLE_NOT_AGENT_EXECUTION'};
console.log(JSON.stringify(result));
