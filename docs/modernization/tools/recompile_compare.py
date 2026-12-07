#!/usr/bin/env python3
"""Compare original Python 2.4 bytecode with fresh Python 2.4.6 compilation; execute neither."""
import collections,hashlib,json,pathlib,subprocess
from xdis.load import load_module
BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
root=pathlib.Path("../legacy-rootfs/audit")
out=pathlib.Path("../p00-review/recompile-final")
out.mkdir(exist_ok=True)
def digest(obj):return hashlib.sha256(json.dumps(obj,ensure_ascii=True,sort_keys=True).encode()).hexdigest()
def codeval(x):
 if hasattr(x,"co_code"):return ["code",fp(x)]
 if isinstance(x,tuple):return ["tuple",[codeval(i) for i in x]]
 return [type(x).__name__,repr(x)]
def fp(c):
 return digest([c.co_argcount,c.co_nlocals,c.co_stacksize,c.co_flags,c.co_code.hex() if isinstance(c.co_code,bytes) else c.co_code.encode("latin1").hex(),list(c.co_names),list(c.co_varnames),list(c.co_freevars),list(c.co_cellvars),[codeval(x) for x in c.co_consts]])
def funcs(c,prefix=""):
 counts=collections.Counter()
 result={}
 for x in c.co_consts:
  if hasattr(x,"co_code"):
   counts[x.co_name]+=1
   n=prefix+x.co_name+"#"+str(counts[x.co_name])
   result[n]=fp(x)
   result.update(funcs(x,n+"."))
 return result
tree=subprocess.check_output(["git","ls-tree","-r","--name-only",BASE],text=True).splitlines()
paths=[p for p in tree if p.endswith((".pyc",".pyo"))]
rows=[]
for p in paths:
 src=p[:-1]
 assert (root/"pinned-source"/src).read_bytes()==subprocess.check_output(["git","show",BASE+":"+src]),src
 assert pathlib.Path(p).read_bytes()==subprocess.check_output(["git","show",BASE+":"+p]),p
 orig=load_module(p)
 new=load_module(str(root/"bytecode-recompiled"/p))
 assert orig[0]==new[0]==(2,4) and orig[2]==new[2]==62061
 a,b=orig[3],new[3]
 match_mode="normal" if p.endswith(".pyc") else "-O"
 if p.endswith(".pyo") and fp(a)!=fp(b):
  oo=load_module(str(root/"bytecode-recompiled-oo"/p))
  assert oo[0]==(2,4) and oo[2]==62061
  if fp(a)==fp(oo[3]):
   b=oo[3];match_mode="-OO"
 aa,bb=funcs(a),funcs(b)
 rows.append(dict(path=p,source=src,original=fp(a),recompiled=fp(b),mode=match_mode,match=fp(a)==fp(b),changed=sorted(k for k in aa.keys()&bb.keys() if aa[k]!=bb[k]),original_only=sorted(aa.keys()-bb.keys()),source_only=sorted(bb.keys()-aa.keys())))
assert len(rows)==705
s=dict(baseline=BASE,input_commit=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip(),compiler="Python 2.4.6 / GCC 10.2.1",compared=len(rows),same=sum(r["match"] for r in rows),different=sum(not r["match"] for r in rows),different_named_code_objects=sum(bool(r["changed"] or r["original_only"] or r["source_only"]) for r in rows),optimized_double_matches=sum(r["mode"]=="-OO" and r["match"] for r in rows),scope="Compare code bytes, constants, flags, stacksize, arguments, names and nested code; ignore filename and line table. Compiler patchlevel, optimization, or stale source can cause differences; no behavioral equivalence inferred from a mismatch.")
(out/"recompile-summary.json").write_text(json.dumps(s,indent=2,sort_keys=True)+"\n")
part=0;buf=[];size=0
for r in rows:
 line=json.dumps(r,sort_keys=True,separators=(",",":"))+"\n"
 if buf and size+len(line)>47000:
  (out/("recompile-catalog-%02d.jsonl"%part)).write_text("".join(buf));part+=1;buf=[];size=0
 buf.append(line);size+=len(line)
if buf:(out/("recompile-catalog-%02d.jsonl"%part)).write_text("".join(buf))
print(json.dumps(s,sort_keys=True))
print("DIFFERENT SOURCE FILES",len({r["source"] for r in rows if not r["match"]}))
print("DIFF PATHS",json.dumps([r["path"] for r in rows if not r["match"]]))
