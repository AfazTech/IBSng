#!/usr/bin/env python3
"""Compare mismatching code objects at instruction level (no execution of legacy bytecode)."""
import collections,difflib,json,pathlib
from xdis import Bytecode,get_opcode_module
from xdis.load import load_module
root=pathlib.Path("../legacy-rootfs/audit")
d=pathlib.Path("docs/modernization/audit/bytecode")
out=pathlib.Path("../p00-review/final-drift")
out.mkdir(exist_ok=True)
opc=get_opcode_module((2,4))
def codes(c,prefix=""):
 result={prefix or "<module>":c}
 n=collections.Counter()
 for x in c.co_consts:
  if hasattr(x,"co_code"):
   n[x.co_name]+=1
   key=(prefix+"." if prefix else "")+x.co_name+"#"+str(n[x.co_name])
   result.update(codes(x,key))
 return result
def ins(c):
 a=list(Bytecode(c,opc));offset={i.offset:j for j,i in enumerate(a)}
 result=[]
 for i in a:
  if i.opname in ("LOAD_CONST",) and hasattr(i.argval,"co_code"):
   arg="<code:"+i.argval.co_name+">"
  elif i.opcode in opc.hasjrel or i.opcode in opc.hasjabs:
   arg="@"+str(offset.get(i.argval,i.argval))
  elif i.has_arg:
   arg=repr(i.argval)
  else:arg=""
  result.append(i.opname+" "+arg)
 return result
rows=[json.loads(l) for f in sorted(d.glob("recompile-catalog-*.jsonl")) for l in f.read_text().splitlines()]
assert len(rows)==len({r["path"] for r in rows})==705
diff=[]
for r in rows:
 if r["match"]:continue
 p=r["path"];old=load_module(p)[3];new=load_module(str(root/("bytecode-recompiled-oo" if p.endswith(".pyo") else "bytecode-recompiled")/p))[3]
 # Mismatching optimized file may be -O rather than -OO; choose closest normalized instruction diff.
 oldc=codes(old)
 def dist(c):
  cc=codes(c)
  return sum(1-difflib.SequenceMatcher(None,ins(oldc[k]),ins(cc[k]),autojunk=False).ratio() for k in oldc.keys()&cc.keys())+len(oldc.keys()^cc.keys())
 mode="normal"
 if p.endswith(".pyo"):
  other=load_module(str(root/"bytecode-recompiled"/p))[3]
  if dist(other)<dist(new):new=other;mode="-O"
  else:mode="-OO"
 newc=codes(new); changes=[]
 for k in sorted(oldc.keys()|newc.keys()):
  a=ins(oldc[k]) if k in oldc else []
  b=ins(newc[k]) if k in newc else []
  if a==b:continue
  # Preserve only changed instructions plus context; each row is source-linked.
  delta=list(difflib.unified_diff(a,b,fromfile="compiled",tofile="source",n=1,lineterm=""))
  changes.append(dict(symbol=k,old_line=oldc[k].co_firstlineno if k in oldc else None,new_line=newc[k].co_firstlineno if k in newc else None,delta=delta))
 diff.append(dict(path=p,source=r["source"],comparison_mode=mode,changes=changes,old_only=r["original_only"],source_only=r["source_only"],status="SOURCE_BASELINE_AUTHORITATIVE; HISTORICAL_VARIANT_REVIEW"))
assert len(diff)==27
for i,r in enumerate(diff):
 (out/("drift-%02d.json"%i)).write_text(json.dumps(r,sort_keys=True,ensure_ascii=True,indent=2)+"\n")
# compact human-readable summary, no giant source dumps
for r in diff:
 print(r["path"],r["comparison_mode"],[(c["symbol"],len(c["delta"])) for c in r["changes"]])
print("FILES",len(diff),"symbols",sum(len(r["changes"]) for r in diff))
