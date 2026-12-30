"""Archive-derived Letta projection of caller-provided virtual markdown; never sync."""
import ast,hashlib,json,pathlib,re,sys
from typing import Dict,Any
import yaml
PIN="56ba9c25552605eec89de8ed3dc6394b625c1993"
CATALOG_PIN="5bcdd177d70fa2b31a754cfcd801e77b2e1ab16a"
CATALOG_SHA="1d624e8fd383c1198c8d42da87b055d591a5760e19607692eb46bbbfe2a58f03"
FILES={"letta/services/memory_repo/path_mapping.py":"36073e3920897dd24577149020cebe2b1f4d264572a9fd278cfd1a1a58335728","letta/services/memory_repo/block_markdown.py":"392b2b73b5f4540386b7d5c7cd93dd48d899cc04793638708e1b0d2f96f0235d"}
def verified(root,rel,want):
    p=pathlib.Path(root)/rel
    if not p.is_file() or p.stat().st_size>1<<20:raise ValueError("source")
    b=p.read_bytes()
    if len(b)>1<<20 or hashlib.sha256(b).hexdigest()!=want:raise ValueError("source")
    return b
def native(root):
    ns={"yaml":yaml,"Dict":Dict,"Any":Any}
    for (rel,sha),name in zip(FILES.items(),("memory_block_label_from_markdown_path","parse_block_markdown")):
        nodes=[x for x in ast.parse(verified(root,rel,sha)).body if isinstance(x,ast.FunctionDef) and x.name==name]
        if len(nodes)!=1:raise ValueError("source")
        exec(compile(ast.Module(body=nodes,type_ignores=[]),"<exact Letta archive source>","exec"),ns)
    return ns
def inspect_yaml(raw):
    # Scan before compose/load. Prevent expansion, custom typing and deep structures.
    tokens=list(yaml.scan(raw))
    if len(tokens)>256 or any(isinstance(t,(yaml.tokens.AnchorToken,yaml.tokens.AliasToken,yaml.tokens.TagToken,yaml.tokens.DirectiveToken)) for t in tokens):raise ValueError("yaml")
    depth=0
    for t in tokens:
        if isinstance(t,(yaml.tokens.BlockMappingStartToken,yaml.tokens.BlockSequenceStartToken,yaml.tokens.FlowMappingStartToken,yaml.tokens.FlowSequenceStartToken)):depth+=1
        if isinstance(t,(yaml.tokens.BlockEndToken,yaml.tokens.FlowMappingEndToken,yaml.tokens.FlowSequenceEndToken)):depth-=1
        if depth>4 or depth<0:raise ValueError("depth")
    node=yaml.compose(raw,Loader=yaml.SafeLoader)
    def walk(x,d=0):
        if d>4:raise ValueError("depth")
        if isinstance(x,yaml.MappingNode):
            if x.tag!="tag:yaml.org,2002:map":raise ValueError("tag")
            keys=set()
            for k,v in x.value:
                if not isinstance(k,yaml.ScalarNode) or k.tag!="tag:yaml.org,2002:str" or k.value in keys or not 1<=len(k.value)<=128:raise ValueError("keys")
                keys.add(k.value);walk(v,d+1)
        elif isinstance(x,yaml.SequenceNode):
            if x.tag!="tag:yaml.org,2002:seq" or len(x.value)>32:raise ValueError("sequence")
            for v in x.value:walk(v,d+1)
        elif not isinstance(x,yaml.ScalarNode) or x.tag not in {"tag:yaml.org,2002:str","tag:yaml.org,2002:bool","tag:yaml.org,2002:int","tag:yaml.org,2002:null"}:raise ValueError("scalar")
    if not isinstance(node,yaml.MappingNode):raise ValueError("frontmatter")
    walk(node);data=yaml.safe_load(raw)
    if type(data) is not dict or set(data)-{"description","limit","read_only","metadata"}:raise ValueError("fields")
    if "description" in data and data["description"] is not None and (type(data["description"]) is not str or len(data["description"])>1024):raise ValueError("description")
    if "limit" in data and (type(data["limit"]) is not int or not 1<=data["limit"]<=1000000):raise ValueError("limit")
    if "read_only" in data and type(data["read_only"]) is not bool:raise ValueError("read_only")
    if "metadata" in data and type(data["metadata"]) is not dict:raise ValueError("metadata")
    return data
def audit(root,catalog,r):
    if yaml.__version__!="6.0.2":raise ValueError("dependency")
    verified(catalog,"README.md",CATALOG_SHA)
    if type(r) is not dict or set(r)!={"path","content"}:raise ValueError("input")
    path=r["path"];text=r["content"]
    if type(path) is not str or not 1<=len(path)<=256 or any(not re.fullmatch(r"[A-Za-z0-9_-][A-Za-z0-9_.-]{0,127}",s) or s in ("..",".") for s in path.split("/")):raise ValueError("path")
    if type(text) is not str or len(text.encode())>8192:raise ValueError("body")
    ns=native(root);label=ns["memory_block_label_from_markdown_path"](path)
    result={"archive_pin":PIN,"catalog_documentation_pin":CATALOG_PIN,"catalog_readme_sha256":CATALOG_SHA,"source_sha256":FILES,"yaml_version":"6.0.2","native_engine":"Letta.memory_block_label_from_markdown_path+parse_block_markdown","scope":"CALLER_VIRTUAL_MARKDOWN_PROJECTION_ONLY","state":"IGNORED_BY_NATIVE_MAPPING","label":"","body_bytes":0,"frontmatter_fields":[],"read_only":False,"persisted":False,"authority_transferred":False,"content_returned":False,"live_server":False}
    if label is None:return result
    data={};body=text
    if text.startswith("---\n"):
        end=text.find("\n---\n",4)
        if end<0:raise ValueError("frontmatter")
        data=inspect_yaml(text[4:end]);body=text[end+5:]
    parsed=ns["parse_block_markdown"](text)
    if parsed!={"value":body,**data}:raise ValueError("native mismatch")
    result.update(state="ARCHIVE_NATIVE_PROJECTION_VERIFIED",label=label,body_bytes=len(body.encode()),frontmatter_fields=sorted(data),read_only=data.get("read_only",False))
    return result
if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(32769)
        if len(raw)>32768:raise ValueError("bound")
        print(json.dumps(audit(sys.argv[1],sys.argv[2],json.loads(raw)),separators=(",",":")))
    except Exception:
        print('{"error":"LETTA_ARCHIVE_PROJECTION_UNCONFIRMED"}');sys.exit(2)
