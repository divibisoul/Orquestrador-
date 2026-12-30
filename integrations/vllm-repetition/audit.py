"""Exact native vLLM repetition detector over a bounded caller token sequence."""
import ast,dataclasses,hashlib,json,pathlib,sys,types
from collections.abc import Sequence
PIN="7dfe3338d5f15dd3ccb233326aa65fde46e427ad"
FILES={"vllm/v1/core/sched/utils.py":"b6583424b6da15000545cd926ec887ee591bae8a56e6734b8ddf8f9e8f90cc4b","vllm/sampling_params.py":"3c37c655a0a60851e3d96d946eb10d1cbb347dee6cd143f38a7fc18c6f66dd8b"}
def native(root):
    parsed=[]
    for rel,want in FILES.items():
        p=pathlib.Path(root)/rel
        if not p.is_file() or p.stat().st_size>1<<20:raise ValueError("source")
        b=p.read_bytes()
        if len(b)>1<<20 or hashlib.sha256(b).hexdigest()!=want:raise ValueError("source")
        parsed.append(ast.parse(b))
    selected=[x for x in parsed[1].body if isinstance(x,ast.ClassDef) and x.name=="RepetitionDetectionParams"]
    functions=[x for x in parsed[0].body if isinstance(x,ast.FunctionDef) and x.name in {"_has_repeating_pattern","check_sequence_repetition"}]
    if len(selected)!=1 or len(functions)!=2:raise ValueError("source")
    module=types.ModuleType("verified_vllm_repetition");sys.modules[module.__name__]=module
    module.__dict__.update(dataclass=dataclasses.dataclass,Sequence=Sequence)
    # The source constructor's invalid parameter exception path is unreachable:
    # local boundary validates a deliberately narrower positive range first.
    exec(compile(ast.Module(body=selected+functions,type_ignores=[]),"<exact vLLM source>","exec"),module.__dict__)
    return module
def audit(root,r):
    if type(r) is not dict or set(r)!={"token_ids","min_pattern_size","max_pattern_size","min_count"}:raise ValueError("input")
    tokens=r["token_ids"];lo=r["min_pattern_size"];hi=r["max_pattern_size"];count=r["min_count"]
    if type(tokens) is not list or not 1<=len(tokens)<=4096 or any(type(x) is not int or not 0<=x<=2147483647 for x in tokens):raise ValueError("tokens")
    if any(type(x) is not int for x in (lo,hi,count)) or not 1<=lo<=hi<=64 or not 2<=count<=16:raise ValueError("parameters")
    m=native(root);params=m.RepetitionDetectionParams(max_pattern_size=hi,min_pattern_size=lo,min_count=count)
    found=m.check_sequence_repetition(tokens,params)
    return {"source_pin":PIN,"source_sha256":FILES,"native_engine":"vLLM.check_sequence_repetition","scope":"CALLER_TOKEN_TAIL_REPETITION_ONLY","token_count":len(tokens),"min_pattern_size":lo,"max_pattern_size":hi,"min_count":count,"repetition_detected":found,"inference_executed":False,"generation_stopped":False,"token_ids_returned":False}
if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(65537)
        if len(raw)>65536:raise ValueError("bound")
        print(json.dumps(audit(sys.argv[1],json.loads(raw)),separators=(",",":")))
    except Exception:
        print('{"error":"VLLM_REPETITION_UNCONFIRMED"}');sys.exit(2)
