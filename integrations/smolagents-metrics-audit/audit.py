"""Execute exact pinned smolagents native monitoring over caller-reported step observations."""
import ast,dataclasses,hashlib,json,pathlib,sys,types
from rich.text import Text
PIN="c30b115286e000e98711fae5e85993547b73d826"
REL="src/smolagents/monitoring.py"
SHA="bce3de91526054e0f6f0b795ecca4e374dac5166aa66514d3b621ac4394659fa"
def native(root):
    p=pathlib.Path(root)/REL
    if not p.is_file() or p.stat().st_size>1<<20:raise ValueError("source")
    b=p.read_bytes()
    if len(b)>1<<20 or hashlib.sha256(b).hexdigest()!=SHA:raise ValueError("source")
    chosen=[x for x in ast.parse(b).body if isinstance(x,ast.ClassDef) and x.name in {"TokenUsage","Timing","Monitor"}]
    if len(chosen)!=3:raise ValueError("source")
    m=types.ModuleType("verified_smolagents_monitor");sys.modules[m.__name__]=m
    m.__dict__.update(dataclass=dataclasses.dataclass,field=dataclasses.field,Text=Text)
    exec(compile(ast.Module(body=chosen,type_ignores=[]),"<exact smolagents native monitoring>","exec"),m.__dict__)
    return m
class LocalSink:
    def __init__(self):self.count=0
    def log(self,value,level):
        if not isinstance(value,Text) or level!=1:raise ValueError("log")
        self.count+=1
def audit(root,r):
    if type(r) is not dict or set(r)!={"steps"} or type(r["steps"]) is not list or not 1<=len(r["steps"])<=64:raise ValueError("input")
    m=native(root);sink=LocalSink();monitor=m.Monitor(None,sink);unreported=0
    for s in r["steps"]:
        if type(s) is not dict or set(s)!={"duration_ms","token_usage"} or type(s["duration_ms"]) is not int or not 0<=s["duration_ms"]<=120000:raise ValueError("step")
        usage=s["token_usage"]
        if usage is None:unreported+=1;tokens=None
        else:
            if type(usage) is not dict or set(usage)!={"input_tokens","output_tokens"} or any(type(v) is not int or not 0<=v<=1000000 for v in usage.values()):raise ValueError("usage")
            tokens=m.TokenUsage(**usage)
        monitor.update_metrics(types.SimpleNamespace(timing=m.Timing(start_time=0.0,end_time=s["duration_ms"]/1000),token_usage=tokens))
    result=monitor.get_total_token_counts().dict();durations=[round(x*1000) for x in monitor.step_durations]
    result.update(source_pin=PIN,source_sha256=SHA,native_engine="smolagents.Monitor.update_metrics+TokenUsage+Timing",scope="CALLER_REPORTED_STEP_METRICS_ONLY",step_count=len(durations),duration_ms=durations,total_duration_ms=sum(durations),unreported_steps=unreported,logged_steps=sink.count,provider_called=False,model_usage_attested=False,persisted=False)
    monitor.reset();result["reset_verified"]=not monitor.step_durations and monitor.get_total_token_counts().total_tokens==0
    return result
if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(32769)
        if len(raw)>32768:raise ValueError("bound")
        print(json.dumps(audit(sys.argv[1],json.loads(raw)),separators=(",",":")))
    except Exception:
        print('{"error":"SMOLAGENTS_NATIVE_METRICS_UNCONFIRMED"}');sys.exit(2)
