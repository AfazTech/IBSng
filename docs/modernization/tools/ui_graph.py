#!/usr/bin/env python3
"""Audit UI source graph using pinned literal relationships, not guessed behavioral parity."""
import collections,json,pathlib,posixpath,re,subprocess
D=pathlib.Path("docs/modernization")
OUT=pathlib.Path("../p00-review")
BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
def rows(pattern):
 return [json.loads(l) for f in sorted(D.glob(pattern)) for l in f.read_text().splitlines() if l.strip()]
ui={r["path"]:r for r in rows("audit/semantic/ui-contracts-*.jsonl")}
assert len(ui)==577
rpc={r["key"]:r["ledger_ids"] for r in rows("audit/runtime/coverage-crosswalk.jsonl") if r["kind"]=="rpc"}
assert len(rpc)==166
ledger=rows("feature-ledger.jsonl")
legpath=collections.defaultdict(set)
for e in ledger:
 for p in e["source_paths"]:legpath[p].add(e["id"])
wrappers=collections.defaultdict(list)
for r in rows("audit/semantic/php-rpc-wrappers-*.jsonl"):wrappers[r["cls"].lower()].append(r)
sources={p:subprocess.check_output(["git","show",BASE+":"+p]).decode("utf8","replace") for p in ui}
edges=collections.defaultdict(set)
tpl=collections.defaultdict(set)
unresolved=[]
def path_matches(p,x,roots):
 if any(c in x for c in "{}$"):return []
 vals=[posixpath.normpath(posixpath.join(posixpath.dirname(p),x)),*(posixpath.normpath(posixpath.join(root,x.lstrip("/"))) for root in roots)]
 return sorted(set(v for v in vals if v in ui))
for p,r in ui.items():
 for inc in r["includes"]:
  hits=path_matches(p,inc,["interface/IBSng/inc","interface/IBSng"])
  if len(hits)==1:edges[p].add(hits[0])
  else:unresolved.append([p,"include",inc,hits])
 for t in r["templates"]:
  hits=path_matches(p,t,["interface/smarty/templates"])
  if len(hits)==1:tpl[p].add(hits[0])
  else:unresolved.append([p,"template",t,hits])
def closure(p,graph):
 found=set();todo=list(graph.get(p,()))
 while todo:
  x=todo.pop()
  if x in found:continue
  found.add(x);todo.extend(graph.get(x,()))
 return found
# Wrapper name and actual constructor use, plus include reachability.
graph=[]
for p,r in ui.items():
 calls=[]
 for n in r["direct_rpc"]:
  if n in rpc:calls.append(dict(rpc=n,kind="literal_rpc",ledger_ids=rpc[n]))
  else:unresolved.append([p,"rpc",n,[]])
 inc=closure(p,edges)|{p}
 for cls in r["request_classes"]:
  candidates=wrappers.get(cls.lower(),[])
  hits=[w for w in candidates if w["path"] in inc]
  if len(hits)==1:
   w=hits[0];calls.append(dict(rpc=w["rpc"],kind="wrapper_via_include",wrapper=w["cls"],path=w["path"],line=w["line"],ledger_ids=rpc[w["rpc"]]))
  elif candidates:unresolved.append([p,"wrapper_include",cls,[w["path"] for w in candidates]])
 graph.append(dict(path=p,sha=r["sha"],include_targets=sorted(edges[p]),template_targets=sorted(tpl[p]),rpc_calls=calls,source_ledger_ids=sorted(legpath[p])))
graph_by={r["path"]:r for r in graph}
# Attribute controls: exact same token in a template and in linked PHP request params.
# No inference of handler semantics from a name alone.
parents=collections.defaultdict(set)
for p,r in ui.items():
 if p.endswith(".php"):
  for child in closure(p,tpl):parents[child].add(p)
controls=[]
for p,r in ui.items():
 candidates=({p} if p.endswith(".php") else set())|parents[p]
 for typ in ("html_names","smarty_names"):
  for i,(line,name) in enumerate(r[typ]):
   hits=[q for q in sorted(candidates) if name in ui[q]["params"]]
   linked=sorted({x for q in hits for x in legpath[q]}|{x for q in hits for call in graph_by[q]["rpc_calls"] for x in call["ledger_ids"]})
   controls.append(dict(id="ui-control:"+p+":"+typ+":"+str(i)+":"+name,path=p,line=line,name=name,kind=typ,matching_controller_params=hits,related_ledger_candidates=linked,status="PARAMETER_MATCH" if hits else "REVIEW_REQUIRED"))
assert len(controls)==1089
reg=[r for r in rows("audit/obligations/register-*.jsonl")]
assert len(reg)==2736 and len({r[0] for r in reg})==2736
assert {r[0] for r in reg if r[0].startswith("ui-control:")}=={r["id"] for r in controls}
summary=dict(baseline=BASE,input_commit=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip(),ui_sources=len(ui),include_edges=sum(len(v) for v in edges.values()),template_edges=sum(len(v) for v in tpl.values()),literal_rpc_links=sum(c["kind"]=="literal_rpc" for r in graph for c in r["rpc_calls"]),wrapper_include_links=sum(c["kind"]=="wrapper_via_include" for r in graph for c in r["rpc_calls"]),distinct_linked_rpc=len({c["rpc"] for r in graph for c in r["rpc_calls"]}),controls=len(controls),control_parameter_matches=sum(bool(r["matching_controller_params"]) for r in controls),control_ledger_candidates=sum(bool(r["related_ledger_candidates"]) for r in controls),unresolved_refs=len(unresolved),scope="Exact literal graph and candidate parameter name matches. No full control-to-action semantics or authorization proof; dynamic include resolution and helpers remain review required.")
for name,items in [("ui-graph",graph),("ui-parameter-links",controls),("ui-unresolved",unresolved)]:
 buf=[];size=0;part=0
 for r in items:
  s=json.dumps(r,sort_keys=True,separators=(",",":"))+"\n"
  if buf and size+len(s)>47000:
   (OUT/("%s-%02d.jsonl"%(name,part))).write_text("".join(buf));buf=[];size=0;part+=1
  buf.append(s);size+=len(s)
 if buf:(OUT/("%s-%02d.jsonl"%(name,part))).write_text("".join(buf))
(OUT/"ui-graph-summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
print(json.dumps(summary,sort_keys=True))
