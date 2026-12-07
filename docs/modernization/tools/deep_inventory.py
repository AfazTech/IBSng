#!/usr/bin/env python3
"""Pinned-tree audit coverage and static schema/UI/dependency catalogs; never execute source."""
import argparse,collections,hashlib,json,re,subprocess
from pathlib import Path,PurePosixPath
from html.parser import HTMLParser
BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
UPSTREAM="1f00009e0100c0a724e9dd63e117a87254887eaa"
def git(*a): return subprocess.check_output(["git",*a])
def split_sql(text):
    # PostgreSQL DDL subset: keep nested types and quoted literals together.
    pieces=[]; start=0; depth=0; q=None; i=0
    while i<len(text):
        c=text[i]
        if q:
            if c==q:
                if i+1<len(text) and text[i+1]==q: i+=2; continue
                q=None
        elif c in "'\"": q=c
        elif c=="(": depth+=1
        elif c==")": depth-=1
        elif c=="," and depth==0:
            pieces.append(text[start:i].strip()); start=i+1
        i+=1
    pieces.append(text[start:].strip())
    return pieces
def schema(text):
    clean=re.sub(r"--[^\n]*","",text)
    out=[]
    for m in re.finditer(r"\bcreate\s+table\s+([\w.]+)\s*\((.*?)\)\s*;",clean,re.I|re.S):
        clauses=split_sql(m[2])
        columns=[]; constraints=[]
        for c in clauses:
            if re.match(r"^(primary|foreign|unique|check|constraint|exclude)\b",c,re.I): constraints.append(c)
            elif c:
                parts=c.split(None,1)
                columns.append(dict(name=parts[0],definition=parts[1] if len(parts)>1 else ""))
        out.append(dict(table=m[1],columns=columns,constraints=constraints))
    return out
class Forms(HTMLParser):
    def __init__(self): super().__init__(convert_charrefs=False); self.fields=[]
    def handle_starttag(self,tag,attrs):
        if tag in ("input","select","textarea","button"):
            a=dict(attrs)
            if a.get("name"): self.fields.append(dict(tag=tag,name=a["name"],type=a.get("type",""),line=self.getpos()[0]))
def ui(text):
    parser=Forms(); parser.feed(text)
    tags=[]
    for m in re.finditer(r'\{([A-Za-z_]\w*)\s+([^{}]*?)\}',text,re.S):
        n=re.search(r'\bname\s*=\s*(?:"([^"]+)"|\x27([^\x27]+)\x27|([^\s}]+))',m[2])
        if n: tags.append(dict(tag=m[1],name=next(v for v in n.groups() if v is not None),line=text.count("\n",0,m.start())+1))
    refs=sorted(set(re.findall(r'(?:/IBSng/|\.\./)[A-Za-z0-9_./-]+\.php',text)))
    return dict(html=parser.fields,smarty=tags,links=refs)
def methods(text):
    return sorted(set(re.findall(r"^\s*def\s+(\w+)\s*\(",text,re.M)))
def collect(upstream):
    rows=[]; u=[]; conf=[]; deps=[]; licenses=[]; migrations=[]; addons=collections.defaultdict(list); drivers=[]; pyrad=[]
    for item in git("ls-tree","-r","-z","--long",BASE).split(b"\0"):
        if not item: continue
        meta,p=item.split(b"\t",1); mode,kind,sha,size=meta.decode().split(); path=p.decode("utf-8","surrogateescape")
        ext=PurePosixPath(path).suffix.lower()
        typ=("bytecode" if ext in (".pyc",".pyo") else "asset" if ext in (".gif",".png",".jpg",".ico") else "document" if ext in (".pdf",".bz2") else "source_or_config")
        rows.append(dict(path=path,sha=sha,mode=mode,kind=kind,size=int(size) if size!="-" else None,category=typ,review="PENDING_SEMANTIC_REVIEW" if typ=="source_or_config" else "CLASSIFICATION_ONLY"))
        if path.startswith("addons/"): addons[path.split("/")[1]].append(path)
        if kind!="blob" or mode=="120000" or typ!="source_or_config": continue
        t=git("cat-file","blob",sha).decode("utf-8","replace")
        if ext==".tpl" or path.startswith("interface/IBSng/") and ext==".php":
            a=ui(t); u.append(dict(path=path,sha=sha,**a))
        if path=="core/defs.py":
            for m in re.finditer(r"^([A-Z][A-Z0-9_]+)\s*=",t,re.M): conf.append(dict(path=path,sha=sha,name=m[1],line=t.count("\n",0,m.start())+1))
        if path=="db/defs.sql":
            for m in re.finditer(r"insert\s+into\s+defs\s*\([^)]*\)\s*values\s*\(\s*'([^']+)'",t,re.I): conf.append(dict(path=path,sha=sha,name=m[1],line=t.count("\n",0,m.start())+1))
        if path.startswith("db/") and ext==".sql":
            for m in re.finditer(r"^\s*(create|alter|drop)\s+(table|sequence|index|function|trigger|view)\s+([^\s(;]+)",t,re.I|re.M): migrations.append(dict(path=path,sha=sha,verb=m[1].lower(),kind=m[2].lower(),name=m[3],line=t.count("\n",0,m.start())+1))
        if ext==".py":
            imports=sorted(set(re.findall(r"^\s*(?:from|import)\s+([A-Za-z_]\w*(?:\.\w+)*)",t,re.M)))
            if imports: deps.append(dict(path=path,sha=sha,imports=imports))
        if re.search(r"copyright|general public license|redistribution and use|licensed under",t[:6000],re.I):
            licenses.append(dict(path=path,sha=sha))
        if path.startswith("core/ras/rases/") and ext==".py" and path.endswith("/__init__.py")==False:
            drivers.append(dict(path=path,sha=sha,methods=methods(t)))
        if path.startswith("radius_server/pyrad/") and ext==".py":
            other=upstream/"pyrad"/PurePosixPath(path).name
            old=set(methods(t)); new=set(methods(other.read_text())) if other.is_file() else set()
            pyrad.append(dict(path=path,sha=sha,upstream_exists=other.is_file(),legacy_only_names=sorted(old-new),common_names=sorted(old&new),upstream_only_names=sorted(new-old)))
    tables=schema(git("show",BASE+":db/tables.sql").decode())
    return dict(paths=rows,ui=u,config=conf,imports=deps,license_candidates=licenses,ddl=migrations,addons=dict(addons),drivers=drivers,pyrad=pyrad,tables=tables)
def main():
    p=argparse.ArgumentParser(); p.add_argument("--upstream",type=Path,required=True); p.add_argument("--output",type=Path,required=True); a=p.parse_args()
    assert git("-C",str(a.upstream),"rev-parse","HEAD").decode().strip()==UPSTREAM
    data=collect(a.upstream)
    a.output.mkdir(parents=True,exist_ok=True)
    for k,v in data.items():
        # split into sub-60KB JSONL chunks for transport; dictionaries remain single logical rows
        rows=[dict(name=n,paths=ps) for n,ps in sorted(v.items())] if isinstance(v,dict) else v
        chunks=[]; part=[]; length=0
        for r in rows:
            s=json.dumps(r,ensure_ascii=True,separators=(",",":"))+"\n"
            if part and length+len(s)>55000: chunks.append(part); part=[]; length=0
            part.append(s); length+=len(s)
        if part: chunks.append(part)
        for i,c in enumerate(chunks): (a.output/f"{k}-{i:02}.jsonl").write_text("".join(c))
    counts={k:len(v) for k,v in data.items()}
    counts.update(columns=sum(len(r["columns"]) for r in data["tables"]),html_fields=sum(len(r["html"]) for r in data["ui"]),smarty_named_tags=sum(len(r["smarty"]) for r in data["ui"]))
    print(json.dumps(dict(baseline=BASE,upstream=UPSTREAM,counts=counts,path_types=dict(collections.Counter(r["category"] for r in data["paths"])),files=sorted(p.name for p in a.output.glob("*.jsonl"))),sort_keys=True))
if __name__=="__main__": main()
