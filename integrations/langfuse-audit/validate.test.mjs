import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import {fileURLToPath} from "node:url";
import test from "node:test";
const bridge=fileURLToPath(new URL("./validate.mjs",import.meta.url));
const run=(input)=>{
 const result=spawnSync(process.execPath,["--no-warnings",bridge],{input:JSON.stringify(input),encoding:"utf8",timeout:3000,maxBuffer:65536});
 assert.equal(result.status,0,result.stderr);return JSON.parse(result.stdout).result;
};
test("exact original Langfuse rejects malformed collections, absent IDs and pathological array-likes",()=>{
 const result=run([{resource:{attributes:{}},scopeSpans:[{scope:{name:"local-test"},spans:[{traceId:null,spanId:false},{traceId:{length:800000000},spanId:"ok"},{traceId:"arbitrary",spanId:"also-arbitrary",attributes:{}}]}]}]);
 assert.equal(result.totalSpanCount,3);assert.equal(result.invalidSpanCount,3);assert.equal(result.malformedCollectionCount,1);
 assert.equal(result.reasonCounts["traceId:absent"],1);assert.equal(result.reasonCounts["traceId:not_an_id"],1);
 assert.equal(result.reasonCounts["attributes:not_an_array"],1);
});
test("original shape check is not strict OTLP hex check",()=>{
 const result=run([{scopeSpans:[{spans:[{traceId:"arbitrary",spanId:"not-hex"}]}]}]);
 assert.equal(result.totalSpanCount,1);assert.equal(result.invalidSpanCount,0);
});
