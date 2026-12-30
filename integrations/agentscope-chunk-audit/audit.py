"""Exact AgentScope approximate-token splitter on caller supplied sections."""
import ast,hashlib,json,pathlib,re,sys
from bisect import bisect_right
from itertools import accumulate
PIN="72f3f6fa0b2fc38b8517f408ab616f0f2bd229e6"
REL="src/agentscope/rag/_chunker/_approx_token_chunker.py"
SHA="b0184e3b4ca98aa518f5e01f078fab9b1abd924a9c85255dfd8d59d59502a34d"
def native(root,size,overlap):
    p=pathlib.Path(root)/REL
    if not p.is_file() or p.stat().st_size>65536:raise ValueError("source")
    raw=p.read_bytes()
    if len(raw)>65536 or hashlib.sha256(raw).hexdigest()!=SHA:raise ValueError("source")
    classes=[x for x in ast.parse(raw).body if isinstance(x,ast.ClassDef) and x.name=="ApproxTokenChunker"]
    if len(classes)!=1:raise ValueError("source")
    methods=[x for x in classes[0].body if isinstance(x,ast.FunctionDef) and x.name in ("_split_text","_approx_count_tokens")]
    if len(methods)!=2:raise ValueError("source")
    # Exact native methods in a small local projection; no embedding, model or AgentScope server.
    node=ast.ClassDef(name="NativeSplitProjection",bases=[],keywords=[],body=methods,decorator_list=[])
    if hasattr(node,"type_params"):node.type_params=[]
    ns={"bisect_right":bisect_right,"accumulate":accumulate};module=ast.fix_missing_locations(ast.Module(body=[node],type_ignores=[]))
    exec(compile(module,"<exact native AgentScope methods>","exec"),ns)
    splitter=ns["NativeSplitProjection"]();splitter.chunk_size=size;splitter.overlap=overlap;return splitter
def audit(root,r):
    if type(r) is not dict or set(r)!={"sections","chunk_size","overlap"}:raise ValueError("input")
    sections=r["sections"];size=r["chunk_size"];overlap=r["overlap"]
    if type(size) is not int or type(overlap) is not int or not 1<=size<=1024 or not 0<=overlap<size:raise ValueError("parameters")
    if type(sections) is not list or not 1<=len(sections)<=8:raise ValueError("sections")
    seen=set();total=0;chunks=[]
    splitter=native(root,size,overlap)
    for s in sections:
        if type(s) is not dict or set(s)!={"id","text"} or type(s["id"]) is not str or not re.fullmatch(r"[A-Za-z0-9_-]{1,64}",s["id"]) or s["id"] in seen or type(s["text"]) is not str or not s["text"]:raise ValueError("section")
        seen.add(s["id"]);text=s["text"];offsets=[0,*accumulate(len(c.encode()) for c in text)];total+=offsets[-1]
        if total>8192:raise ValueError("bound")
        pieces=splitter._split_text(text);start=0;covered=0
        for piece in pieces:
            end=start+len(piece)
            if not piece or end>len(text) or text[start:end]!=piece or start>covered:raise ValueError("native mismatch")
            chunks.append({"section_id":s["id"],"start":offsets[start],"end":offsets[end],"approx_tokens":splitter._approx_count_tokens(piece)})
            if len(chunks)>128:raise ValueError("chunk bound")
            covered=max(covered,end)
            if end<len(text):start=max(bisect_right(offsets,offsets[end]-overlap*4)-1,start+1)
        if covered!=len(text):raise ValueError("coverage")
    return {"source_pin":PIN,"source_sha256":SHA,"native_engine":"AgentScope.ApproxTokenChunker._split_text","scope":"CALLER_SECTION_UTF8_CHUNK_PROJECTION_ONLY","chunk_size":size,"overlap":overlap,"section_count":len(sections),"input_bytes":total,"chunks":chunks,"coverage_verified":True,"approximate_not_tokenizer":True,"embedding_executed":False,"persisted":False,"content_returned":False}
if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(32769)
        if len(raw)>32768:raise ValueError("bound")
        print(json.dumps(audit(sys.argv[1],json.loads(raw)),separators=(",",":")))
    except Exception:
        print('{"error":"AGENTSCOPE_CHUNK_UNCONFIRMED"}');sys.exit(2)
