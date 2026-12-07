#!/usr/bin/env python3
"""Build a source-bound P00 review index; preserve exact anchors and unresolved cases."""
import collections,hashlib,json,pathlib,re,subprocess
D=pathlib.Path("docs/modernization"); BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
OUT=pathlib.Path("../p00-review/p00-exit");OUT.mkdir(exist_ok=True)
def git(*a):return subprocess.check_output(["git",*a])
def rows(p):return [json.loads(l) for f in sorted(D.glob(p)) for l in f.read_text().splitlines() if l.strip()]
manifest=rows("audit/deep/paths-*.jsonl");tree={r["path"]:r for r in manifest}
actual={}
for raw in git("ls-tree","-r","-z",BASE).split(b"\0"):
 if raw:
  meta,p=raw.split(b"\t",1);actual[p.decode()]=meta.decode().split()[2]
assert len(tree)==len(actual)==2147 and {p:r["sha"] for p,r in tree.items()}==actual
ledger=rows("feature-ledger.jsonl"); ids={r["id"] for r in ledger}
assert len(ids)==len(ledger) and len(ledger)>=577
by=collections.defaultdict(list)
for r in ledger:
 assert r["baseline_sha"]==BASE and all(p in tree for p in r["source_paths"])
 for p in r["source_paths"]:by[p].append(r["id"])
reg=rows("audit/obligations/register-*.jsonl");assert len(reg)==len({r[0] for r in reg})==2736
reg_by=collections.defaultdict(list)
for r in reg:
 assert r[1] in tree and all(i in ids for i in r[6])
 reg_by[r[1]].append(r[0])
def source(p):return git("show",BASE+":"+p).decode("utf8","replace")
def owner(p):
 if p.startswith("core/"):
  k=p.split("/")[1].split(".")[0]
  phase={"admin":"P05","login":"P05","user":"P05/P06/P07","group":"P05","charge":"P05/P06","db":"P03","defs_lib":"P01/P03","server":"P07","threadpool":"P01","event":"P01/P07","lib":"P01/P04/P05/P07","ras":"P04/P07","plugins":"P02","debug":"P01/P07"}.get(k,"P07")
  return "core/"+k,phase
 if p.startswith("radius_server/"):return "radius","P04"
 if p.startswith("db/"):return "persistence","P03"
 if p.startswith("addons/"):return "integrations/"+p.split("/")[1],"P07"
 if p.startswith("interface/"):return "ui","P08"
 return "operations","P10"
extra=[]
def add(kind,key,p,line,contract,rule):
 o,phase=owner(p);extra.append(dict(id=kind+":"+key,kind=kind,path=p,blob=actual[p],line=line,owner=o,phase=phase,contract=contract,acceptance=rule,ledger_ids=by[p],state="DISCOVERED"))
# Exact declaration lines; nested class/function identities from Python 2 AST catalog.
sym=rows("audit/semantic/python-symbols-*.jsonl");assert len(sym)==454
for r in sym:
 p=r["path"];assert r["sha"]==actual[p]
 ls=source(p).splitlines()
 for line,name in r["symbols"]:
  assert re.search(r"\bdef\s+"+re.escape(name.split(".")[-1])+r"\s*\(",ls[line-1])
  add("python-symbol",p+":"+str(line)+":"+name,p,line,{"symbol":name,"declaration":ls[line-1].strip()},"Trace call sites, domain inputs/outputs, authorization and side effects; map or prove internal/obsolete with evidence before replacement.")
# Every dictionary directive, including vendor scopes, VALUE, aliases and comments stripped.
for p in sorted(x for x in tree if x.startswith("radius_server/dictionary")):
 scope=None
 for i,line in enumerate(source(p).splitlines(),1):
  text=line.split("#",1)[0].strip()
  if not text:continue
  t=text.split()
  if t[0]=="BEGIN-VENDOR":scope=t[1]
  add("dictionary",p+":"+str(i),p,i,{"directive":text,"vendor":scope},"Preserve wire number/type/vendor/value and include semantics; compare encoding/decoding against legacy dictionary.")
  if t[0]=="END-VENDOR":scope=None
# Error/prompt/locale keys and all template config sections.
for p in ["core/errors.py","interface/IBSng/inc/errors.php","addons/asterisk/agi-bin/languages/en.py","addons/asterisk/agi-bin/languages/fa.py","interface/IBSng/inc/lang.php","interface/IBSng/inc/defs.php"]+sorted(x for x in tree if x.startswith("interface/smarty/configs/")):
 if p not in tree:continue
 for i,line in enumerate(source(p).splitlines(),1):
  if p.endswith(".conf"):
   m=re.match(r"\s*(?:\[([^\]]+)\]|([A-Za-z_][\w.-]*)\s*=)",line)
   if m:add("template-config",p+":"+str(i),p,i,{"key":m.group(1) or m.group(2),"declaration":line.strip()},"Preserve configuration purpose, override, labels and consumers.")
  elif p.endswith("defs.php"):
   m=re.search(r"\bdefine\s*\(\s*['\"]([^'\"]+)['\"]",line)
   if m:add("php-config",p+":"+str(i),p,i,{"name":m.group(1)},"Preserve typed meaning, default and override, replace secrets and paths safely.")
  else:
   for j,m in enumerate(re.finditer(r"['\"]([A-Za-z_][\w.-]*)['\"]\s*(?::|=>)",line)):
    add("message-key",p+":"+str(i)+":"+str(j),p,i,{"key":m.group(1)},"Preserve message/voice prompt identifier, formatting arguments, locale and fallback; source remains canonical payload.")
# Every path is tracked, with previous exact provenance and references.
disposition=rows("audit/provenance/path-disposition-*.jsonl");assert len(disposition)==2147
disp={r[0]:r for r in disposition}
paths=[]
for p,r in sorted(tree.items()):
 assert disp[p][1]==r["sha"]
 o,phase=owner(p)
 paths.append(dict(path=p,sha=r["sha"],category=r["category"],owner=o,phase=phase,reuse=disp[p][4],feature_ids=by[p],prior_contract_count=len(reg_by[p]),new_contract_count=0,review="REFERENCE_ONLY" if r["category"]=="bytecode" else "SOURCE_TRACKED"))
for r in extra:assert r["path"] in tree and r["blob"]==actual[r["path"]]
count=collections.Counter(r["path"] for r in extra)
for r in paths:r["new_contract_count"]=count[r["path"]]
assert len(extra)==len({r["id"] for r in extra})
# Resolve exact control source lines with context and action/field classification; no invented controller association.
controls=rows("audit/ui-graph/parameter-links-*.jsonl");assert len(controls)==len({r["id"] for r in controls})==1089
ui=rows("audit/ui-graph/graph-*.jsonl");assert len(ui)==len({r["path"] for r in ui})==577
assert {r[0] for r in reg if r[0].startswith("ui-control:")}=={r["id"] for r in controls}
sourcecache={}
control_review=[]
for r in controls:
 p=r["path"];ls=sourcecache.setdefault(p,source(p).splitlines())
 line=r["line"];assert 0<line<=len(ls)
 s=ls[line-1].strip()
 # Source classification, not a proof of action semantics.
 if r["kind"]=="html_names":
  cls="FORM_OR_GENERATED_HTML" if re.search(r"<(?:input|select|textarea|button)\b",s,re.I) else "HTML_CONTEXT_REVIEW"
 else:
  m=re.search(r"\{([A-Za-z_]\w*)",s)
  cls="SMARTY_"+m.group(1) if m else "SMARTY_CONTEXT_REVIEW"
 control_review.append(dict(id=r["id"],path=p,line=line,source_line=s,classification=cls,controller_candidates=r["matching_controller_params"],ledger_candidates=sorted(set(r["related_ledger_candidates"]+by[p])),acceptance="Confirm field/default/visibility/validation/handler or display-only role in phase P08; no deletion by heuristic."))
def write(name,data):
 buf=[];size=0;part=0
 for r in data:
  s=json.dumps(r,sort_keys=True,ensure_ascii=True,separators=(",",":"))+"\n"
  if buf and size+len(s)>47000:
   (OUT/("%s-%02d.jsonl"%(name,part))).write_text("".join(buf));part+=1;buf=[];size=0
  buf.append(s);size+=len(s)
 if buf:(OUT/("%s-%02d.jsonl"%(name,part))).write_text("".join(buf))
write("paths",paths);write("contracts",extra);write("controls",control_review)
summary=dict(baseline=BASE,input_commit=git("rev-parse","HEAD").decode().strip(),paths=len(paths),named_features=len(ledger),prior_contracts=len(reg),additional_contracts=len(extra),additional_kinds=dict(collections.Counter(r["kind"] for r in extra)),ui_sources=len(ui),ui_controls=len(control_review),ui_classifications=dict(collections.Counter(r["classification"] for r in control_review)),scope="Structural completeness of explicitly enumerated source anchors, not behavioral parity or proof of untracked-feature absence.")
(OUT/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
print(json.dumps(summary,sort_keys=True));print("files",len(list(OUT.iterdir())))
