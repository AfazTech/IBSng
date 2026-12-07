#!/usr/bin/env python3
"""Read-only Python 2.4 bytecode/archive crosscheck; no import/exec of legacy bytecode."""
import collections, hashlib, json, pathlib, subprocess, sys, tarfile
from xdis.load import load_module

BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
D=pathlib.Path("docs/modernization")
OUT=pathlib.Path("../p00-review")
def git(*a):return subprocess.check_output(["git",*a])
tree={}
for raw in git("ls-tree","-r","-z",BASE).split(b"\0"):
 if raw:
  meta,p=raw.split(b"\t",1);tree[p.decode()]=meta.decode().split()[2]
symbols={}
for f in sorted(D.glob("audit/semantic/python-symbols-*.jsonl")):
 for l in f.read_text().splitlines():
  r=json.loads(l);symbols[r["path"]]=r
def walk(code,prefix=""):
 for c in code.co_consts:
  if hasattr(c,"co_code"):
   name=c.co_name
   full=prefix+"."+name if prefix else name
   # In Python 2.4 functions use CO_OPTIMIZED|CO_NEWLOCALS; class bodies
   # are not optimized. Preserve unnamed compiler-generated objects separately.
   yield full,c.co_firstlineno,c.co_argcount,c.co_flags,c
   yield from walk(c,full)
def sha(b):return hashlib.sha256(b).hexdigest()
def fingerprint(c):
 # Includes bytecode, constants, varnames, names and argument metadata.
 # Ignores embedded absolute paths and line table only.
 def val(x):
  if hasattr(x,"co_code"):return ["code",fingerprint(x)]
  if isinstance(x,tuple):return ["tuple",[val(i) for i in x]]
  return [type(x).__name__,repr(x)]
 return sha(json.dumps([c.co_argcount,c.co_nlocals,c.co_stacksize,c.co_flags,c.co_code.hex() if isinstance(c.co_code,bytes) else c.co_code.encode("latin1").hex(),list(c.co_names),list(c.co_varnames),list(c.co_freevars),list(c.co_cellvars),[val(x) for x in c.co_consts]],ensure_ascii=True,sort_keys=True).encode())
rows=[];codes={};failed=[]
for p in sorted(x for x in tree if x.endswith((".pyc",".pyo"))):
 source=p[:-1]
 try:
  version,ts,magic,code,*_=load_module(p)
  assert tuple(version)==(2,4) and magic==62061
  assert git("hash-object",p).decode().strip()==tree[p]
  old=list(walk(code));funcs=[(n,line) for n,line,a,f,c in old if f&1 and not n.split(".")[-1].startswith("<")]
  # Catalog AST includes function declarations; compiler adds code objects for classes,
  # lambdas and generator expressions. Compare qualified names with multiplicity.
  expected=[(n,line) for line,n in symbols[source]["symbols"]]
  a=collections.Counter(n for n,line in funcs);b=collections.Counter(n for n,line in expected)
  extras=list((a-b).elements());missing=list((b-a).elements())
  exact_lines=collections.Counter(funcs)==collections.Counter(expected)
  codes[p]=fingerprint(code)
  rows.append(dict(path=p,sha=tree[p],source=source,source_sha=tree[source],python="2.4",function_count=len(funcs),source_function_count=len(expected),extra_function_names=extras,missing_function_names=missing,exact_function_line_anchors=exact_lines,code_fingerprint=codes[p],status="SYMBOL_MATCH" if not extras and not missing else "SYMBOL_DRIFT"))
 except Exception as e:
  failed.append(dict(path=p,error=type(e).__name__+": "+str(e)[:200]))
assert not failed,failed[:10]
pairs=[]
for p in codes:
 if p.endswith(".pyc") and p[:-1]+"o" in codes:
  pairs.append(dict(pyc=p,pyo=p[:-1]+"o",same_fingerprint=codes[p]==codes[p[:-1]+"o"]))
archive=[]
with tarfile.open("core/defs_lib.tar.bz2") as t:
 for m in t:
  assert not m.issym() and not m.islnk() and ".." not in pathlib.PurePosixPath(m.name).parts
  if not m.isfile():continue
  name=m.name;data=t.extractfile(m).read()
  other=None
  if "/.svn/" not in name:other="core/"+name
  elif "/.svn/text-base/" in name:other="core/defs_lib/"+pathlib.Path(name).name.replace(".svn-base","")
  if other:
   assert other in tree
   identical=git("show",BASE+":"+other)==data
   archive.append(dict(member=name,target=other,identical=identical,sha256=sha(data)))
  else:archive.append(dict(member=name,target=None,classification="SVN_METADATA",sha256=sha(data)))
assert all(r.get("identical",True) for r in archive)
summary=dict(baseline=BASE,input_commit=git("rev-parse","HEAD").decode().strip(),bytecode=len(rows),parsed=len(rows),parse_failures=0,source_missing=0,symbol_drift=sum(r["status"]=="SYMBOL_DRIFT" for r in rows),exact_function_line_anchors=sum(r["exact_function_line_anchors"] for r in rows),pairs=len(pairs),pairs_same_fingerprint=sum(p["same_fingerprint"] for p in pairs),archive_comparable=sum(r["target"] is not None for r in archive),archive_identical=sum(r.get("identical",False) for r in archive),archive_metadata=sum(r["target"] is None for r in archive),scope="Static xdis code-object inspection; function symbols and line anchors are not semantic equivalence. No legacy bytecode executed. Differences between optimized/unoptimized variants can be expected.")
for name,items in [("bytecode-catalog",rows),("bytecode-pairs",pairs),("archive-catalog",archive)]:
 chunk=[];size=0;part=0
 for r in items:
  s=json.dumps(r,sort_keys=True,separators=(",",":"))+"\n"
  if chunk and size+len(s)>47000:
   (OUT/("%s-%02d.jsonl"%(name,part))).write_text("".join(chunk));part+=1;chunk=[];size=0
  chunk.append(s);size+=len(s)
 if chunk:(OUT/("%s-%02d.jsonl"%(name,part))).write_text("".join(chunk))
(OUT/"bytecode-summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
print(json.dumps(summary,sort_keys=True))
print("DRIFT SAMPLE",json.dumps([r for r in rows if r["status"]=="SYMBOL_DRIFT"][:12]))
