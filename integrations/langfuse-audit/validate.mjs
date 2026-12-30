// Local metadata-only bridge. Import exact reviewed pure upstream source
// from its verified bytes, never the Langfuse web service, network or SDK.
import {open} from "node:fs/promises";
import {createHash} from "node:crypto";
import {stripTypeScriptTypes} from "node:module";
const pin="f75c661dbe8c6b85523c81486b39e8403ac2c141";
const sha="99eff9a6b40968beaf79507610941b133f7f67e96ee62d1f937625e957d3d3d9";
// The Go adapter executes only these pinned bridge bytes and passes the local
// source path separately. Direct native test execution uses the historical path.
const source=process.argv[1]==="--soul-source" && process.argv[2]
 ? process.argv[2] : new URL("../external/langfuse/packages/shared/src/server/otel/utils.ts",import.meta.url);
const f=await open(source,"r");
const parts=[];let sourceCount=0;
try{
 const stat=await f.stat();
 if(!stat.isFile() || stat.size>1_000_000)throw new Error("source exceeds bound");
 for(;;){
  const buf=Buffer.alloc(65536);const {bytesRead}=await f.read(buf);
  if(!bytesRead)break;
  sourceCount+=bytesRead;if(sourceCount>1_000_000)throw new Error("source exceeds bound");
  parts.push(buf.subarray(0,bytesRead));
 }
}finally{await f.close()}
const bytes=Buffer.concat(parts);
if(createHash("sha256").update(bytes).digest("hex")!==sha) throw new Error("Langfuse source digest mismatch");
const js=stripTypeScriptTypes(bytes.toString("utf8"));
const {validateOtelSpanIds}=await import("data:text/javascript;base64,"+Buffer.from(js).toString("base64"));
let total=0;const chunks=[];
for await (const chunk of process.stdin) {
 total+=chunk.length;if(total>1_000_000)throw new Error("projection exceeds bound");chunks.push(chunk);
}
const input=JSON.parse(Buffer.concat(chunks).toString("utf8"));
if(!Array.isArray(input))throw new Error("resourceSpans must be array");
const result=validateOtelSpanIds(input,{maxSamples:5});
process.stdout.write(JSON.stringify({source_pin:pin,source_sha256:sha,result}));
