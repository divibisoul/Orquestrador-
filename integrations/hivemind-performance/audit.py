"""Read-only native Hivemind EMA applied to observed authenticated Mesh RTTs.
No model training, DHT, distributed allreduce, remote I/O or routing change.
"""
import hashlib
import importlib.util
import json
import math
import pathlib
import sys

PIN="4bd43b77895019b20d18d81d0d0c1a5ab9a10847"
SOURCE_SHA256="f4997b6c8c424b3c29a68b0a797e339b60a3c80e66ee6c80409cc8acb3e03ad9"
ALPHA=0.1
MAX_SAMPLES=32
MAX_NS=30_000_000_000

def audit(root, rows):
    source=pathlib.Path(root)/"hivemind/utils/performance_ema.py"
    if not source.is_file() or source.stat().st_size>64*1024 or hashlib.sha256(source.read_bytes()).hexdigest()!=SOURCE_SHA256:
        raise ValueError("HIVEMIND_SOURCE_UNVERIFIED")
    spec=importlib.util.spec_from_file_location("pinned_hivemind_performance_ema",source)
    module=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    if not isinstance(rows,dict) or len(rows)>6:raise ValueError("HIVEMIND_INPUT_INVALID")
    result=[]
    for peer,samples in sorted(rows.items()):
        if peer not in {f"N{i:02d}" for i in range(1,7)} or not isinstance(samples,list) or not 1<=len(samples)<=MAX_SAMPLES:
            raise ValueError("HIVEMIND_INPUT_INVALID")
        if any(type(n) is not int or n<=0 or n>MAX_NS for n in samples):
            raise ValueError("HIVEMIND_SAMPLE_INVALID")
        ema=module.PerformanceEMA(alpha=ALPHA,paused=True)
        for ns in samples:
            rate=ema.update(task_size=1,interval=ns/1e9)
        if not math.isfinite(rate) or rate<=0:
            raise ValueError("HIVEMIND_RESULT_INVALID")
        result.append({"peer":peer,"sample_count":len(samples),"estimated_seconds_per_authenticated_response":1/rate,"reciprocal_latency_estimate_per_second":rate})
    return {"source_pin":PIN,"source_sha256":SOURCE_SHA256,"native_engine":"Hivemind.PerformanceEMA.update","alpha":ALPHA,"rows":result,"scope":"AUTHENTICATED_MESH_RESPONSE_LATENCY_NOT_REAL_THROUGHPUT_OR_TRAINING","route_policy_changed":False}

if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(65537)
        if len(raw)>65536:raise ValueError("HIVEMIND_INPUT_BOUND")
        out=audit(sys.argv[1],json.loads(raw))
    except Exception:
        out={"status":"HIVEMIND_AUDIT_UNCONFIRMED","source_pin":PIN}
    print(json.dumps(out,allow_nan=False,separators=(",",":")))
