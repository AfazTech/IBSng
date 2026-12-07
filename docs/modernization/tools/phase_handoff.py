#!/usr/bin/env python3
"""Lossless source-bound audit handoff; audit status is not parity."""
import argparse,collections,hashlib,json,pathlib,re,subprocess
P=argparse.ArgumentParser()
P.add_argument("--index",type=pathlib.Path,required=True)
P.add_argument("--out",type=pathlib.Path,required=True)
A=P.parse_args();A.out.mkdir(parents=True,exist_ok=True)
D=pathlib.Path("docs/modernization")
BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
def rows(root,pattern):
 return [json.loads(l) for f in sorted(root.glob(pattern)) for l in f.read_text().splitlines() if l.strip()]
def write(name,obj):
 (A.out/name).write_text(json.dumps(obj,sort_keys=True,indent=2)+"\n")
def jsonl(name,rs):
 (A.out/name).write_text("".join(json.dumps(r,sort_keys=True,separators=(",",":"))+"\n" for r in rs))
head=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
idx=rows(A.index,"paths-*.jsonl");extra=rows(A.index,"contracts-*.jsonl")
ledger=rows(D,"feature-ledger.jsonl");named={r["id"]:r for r in ledger}
prior=rows(D,"audit/obligations/register-*.jsonl");history=rows(D,"audit/history-obligations.jsonl")
tree={}
for raw in subprocess.check_output(["git","ls-tree","-r","-z",BASE]).split(b"\0"):
 if raw:
  meta,p=raw.split(b"\t",1);tree[p.decode()]=meta.decode().split()[2]
assert len(idx)==len(tree)==2147 and {r["path"]:r["sha"] for r in idx}==tree
assert len(named)==len(ledger)==607 and (len(prior),len(extra),len(history))==(2736,6596,6)
def phase(m):
 if m.startswith(("legacy-xmlrpc","integrations","reports","snapshots","ippool","ip-pools","calendar")):return "P07"
 if m.startswith("ui"):return "P08"
 if m.startswith("radius") and m not in ("radius-aaa","radius-accounting","radius/accounting","radius/policy","radius/credentials"):return "P04"
 if m in ("radius-aaa","radius/policy","radius/credentials","identity","admin","permissions","groups","users","subscribers/policy","subscribers/ip-assignment","voip/policy","subscribers/import","nas","nas/ports"):return "P05"
 if m.startswith("nas/adapters"):return "P04/P07"
 if m in ("billing","periodic-accounting","sessions","radius-accounting","radius/accounting","charges"):return "P05/P06"
 if m in ("module-kernel","modules/user-hooks"):return "P02"
 if m=="nas-sdk":return "P02/P04"
 if m=="persistence":return "P03"
 if m=="backup":return "P03/P10"
 if m in ("configuration","kernel","kernel/workers","observability","scheduler"):return "P01"
 raise ValueError("unassigned module "+m)
records=[]
def add(id,kind,paths,owner,phases,acceptance,links,status,evidence):
 assert paths and all(p in tree for p in paths),id
 assert all(i in named for i in links),id
 ps=phases.split("/")
 assert all(re.fullmatch(r"P(?:0[1-9]|10|11|12)",p) for p in ps),id
 records.append(dict(id=id,kind=kind,sources=[dict(path=p,sha=tree[p]) for p in paths],owner=owner,phases=ps,acceptance=acceptance,feature_ids=links,source_state=status,evidence=evidence,modern_state="PENDING",review_required_before_replacement=True))
for r in ledger:
 assert r["baseline_sha"]==BASE and r["status"] in ("DISCOVERED","CHARACTERIZED")
 add(r["id"],"named",r["source_paths"],r["target_module"],phase(r["target_module"]),r["tests"],[r["id"]],r["status"],r["legacy_evidence"])
for id,p,o,ph,e,rule,ids in prior:add(id,"prior",[p],o,ph,rule,ids,"DISCOVERED",e)
for r in extra:add(r["id"],r["kind"],[r["path"]],r["owner"],r["phase"],r["acceptance"],r["ledger_ids"],r["state"],dict(line=r["line"],contract=r["contract"]))
for r in history:add(r["id"],"historical",r["source_paths"],"historical-workflow",r["phase"],r["acceptance"],[],r["state"],r["contract"])
assert len(records)==9945 and len({r["id"] for r in records})==len(records)
for r in idx:
 add("PATH:"+r["path"],"path",[r["path"]],r["owner"],r["phase"],"Review observable behavior and dependencies; resolve reuse restriction; add named IDs for discoveries.",r["feature_ids"],"SOURCE_TRACKED",dict(reuse=r["reuse"],category=r["category"]))
assert len(records)==12092 and len({r["id"] for r in records})==len(records)
jsonl("handoff.jsonl",records)
cols=rows(D,"audit/runtime/columns.jsonl");cons=rows(D,"audit/runtime/constraints.jsonl")
indexes=rows(D,"audit/runtime/indexes.jsonl");funcs=rows(D,"audit/runtime/functions.jsonl")
def owner(t):
 if t.startswith(("admin_","admins")):return "administration"
 if t.startswith("bw_"):return "bandwidth"
 if t.startswith(("charge_","charges","internet_charge","voip_charge","tariff_")):return "billing"
 if t.startswith(("connection_log","credit_change","user_audit")):return "accounting"
 if t.startswith(("ias_","web_analyzer","internet_bw","internet_onlines","voip_onlines")):return "reporting/integrations"
 if t.startswith(("ras","ippool")):return "nas/ip-pools"
 if t in ("defs","ibs_states"):return "kernel/config"
 return "subscribers"
types={"integer":"signed integer","smallint":"signed small integer","bigint":"signed bigint; lossless wire integer/string","numeric":"decimal original precision/scale; no float","timestamp without time zone":"legacy wall clock; explicit timezone to UTC","time without time zone":"wall-clock time; billing timezone","boolean":"boolean; null and wire encoding","text":"text; Unicode, empty and null","character":"fixed character; length/padding","inet":"canonical address/prefix; retain host bits","cidr":"network prefix; containment","macaddr":"validated MAC; canonical equality"}
tables=[]
for t in sorted({r["table_name"] for r in cols}):
 c=[dict(r,target_type=types[r["data_type"]]) for r in cols if r["table_name"]==t]
 tables.append(dict(table=t,owner=owner(t),phase="P03",columns=sorted(c,key=lambda x:x["ordinal_position"]),constraints=[r for r in cons if r["table_name"]==t],indexes=[r for r in indexes if r["tablename"]==t],acceptance="Eloquent migration/import/reconcile exact IDs, values, defaults, nulls, constraints, index semantics; real driver matrix required."))
assert (len(tables),len(cols),len(cons),len(indexes),len(funcs))==(51,236,98,76,17)
assert sum(len(t["constraints"]) for t in tables)==len(cons) and sum(len(t["indexes"]) for t in tables)==len(indexes)
write("schema-handoff.json",dict(tables=tables,functions=[dict(r,target="Laravel transaction/domain service or adapter",acceptance="Trace original SQL body and verify transaction and return semantics.") for r in funcs]))
rpc=rows(D,"audit/semantic/rpc-bodies-*.jsonl")
assert len(rpc)==166 and len({r["name"] for r in rpc})==166
auth=[dict(name=r["name"],path=r["path"],line=r["line"],auth_types=r["contract"]["auth_types"],permissions=r["contract"]["permissions"],calls=r["contract"]["calls"],state="DIRECT_GUARD_RECORDED" if r["contract"]["permissions"] else "TRACE_DELEGATION_AND_NEGATIVE_TEST",release_gate="Test actor, resource scope and deny paths before VERIFIED.") for r in rpc]
jsonl("rpc-security-handoff.jsonl",auth)
summary=dict(baseline=BASE,input_commit=head,paths=len(tree),named_features=len(ledger),prior_contracts=len(prior),source_anchors=len(extra),history_contracts=len(history),handoff_records=len(records),phase_assignments=dict(collections.Counter(p for r in records for p in r["phases"])),states=dict(collections.Counter(r["status"] for r in ledger)),schema=dict(tables=len(tables),columns=len(cols),constraints=len(cons),indexes=len(indexes),functions=len(funcs)),rpc_security=dict(total=len(auth),direct_permission_markers=sum(bool(r["permissions"]) for r in auth),requires_delegation_trace=sum(not r["permissions"] for r in auth)),artifacts={p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in sorted(A.out.iterdir()) if p.is_file() and p.name!="summary.json"},scope="Inventory and handoff verified; not semantic equivalence, release readiness or total feature count.")
write("summary.json",summary);print(json.dumps(summary,sort_keys=True))
