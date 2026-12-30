"""Native FedML weighted federated analytics over numeric route metadata only."""
import ast
import hashlib
import json
import math
import sys
from pathlib import Path
from types import SimpleNamespace
from typing import List,Tuple,Any

PIN="03e11dfee69a458a9820ec4e05b531a5f935eb2b"
SHA="7530a456920ca75333a5920d511489abcf2e0cfeaa610d208563c4e36c3ad768"
path=Path(sys.argv[1]); info=path.stat()
if not path.is_file() or info.st_size>1<<20:raise ValueError("source bound")
raw=path.read_bytes()
if hashlib.sha256(raw).hexdigest()!=SHA:raise ValueError("FedML source digest mismatch")
tree=ast.parse(raw)
cls=[n for n in tree.body if isinstance(n,ast.ClassDef) and n.name=="AVGAggregatorFA"]
if len(cls)!=1:raise ValueError("class missing")
fn=[n for n in cls[0].body if isinstance(n,ast.FunctionDef) and n.name=="aggregate"]
if len(fn)!=1 or fn[0].decorator_list:raise ValueError("method missing")
ns={"List":List,"Tuple":Tuple,"Any":Any,"print":lambda *a,**k:None}
exec(compile(ast.Module(body=fn,type_ignores=[]),"fedml/avg_aggregator.py","exec"),ns)
wire=sys.stdin.read(32769)
if len(wire)>32768:raise ValueError("wire bound")
data=json.loads(wire)
if not isinstance(data,list) or not 1<=len(data)<=256:raise ValueError("group count invalid")
total=0; rows=[]; positive=0
for row in data:
 if not isinstance(row,list) or len(row)!=2:raise ValueError("row invalid")
 n,success=row
 if type(n)!=int or type(success)!=int or n<=0 or success<0 or success>n or n>2**53:raise ValueError("invalid count")
 total+=n;positive+=success
 if total>2**53:raise ValueError("total bound")
 rows.append((n,success/n))
# These are two deterministic partitions of the SAME captured local snapshot,
# not chronological rounds, remote clients, or model weights.
state=SimpleNamespace(total_sample_num=0,server_data=0)
mid=(len(rows)+1)//2
first=ns["aggregate"](state,rows[:mid])
final=ns["aggregate"](state,rows[mid:]) if rows[mid:] else first
if not math.isfinite(final):raise ValueError("nonfinite result")
print(json.dumps({"source_pin":PIN,"source_sha256":SHA,"sample_count":state.total_sample_num,
 "weighted_rate":final,"partitions":2 if rows[mid:] else 1},allow_nan=False))
