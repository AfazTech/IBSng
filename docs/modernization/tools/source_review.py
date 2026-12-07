#!/usr/bin/env python3
"""Read pinned Git blobs; record source-specific UI and addon contracts without execution."""
import collections, json, pathlib, re, subprocess
BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
ROOT=pathlib.Path("docs/modernization")
OUT=pathlib.Path("../p00-review")
def git(*args):
    return subprocess.check_output(["git",*args])
def lines(path):
    return git("show",BASE+":"+path).decode("utf-8","replace")
def hits(text,pattern):
    found=[]
    for m in re.finditer(pattern,text,re.I|re.M):
        found.append([text.count("\n",0,m.start())+1,m.group(1)])
    return found
def values(rows):
    return sorted(set(x[1] for x in rows))
def write(name,rows):
    n=0; buf=[]; size=0
    for row in rows:
        s=json.dumps(row,ensure_ascii=True,sort_keys=True,separators=(",",":"))+"\n"
        if buf and size+len(s)>47000:
            (OUT/(name+"-%02d.jsonl"%n)).write_text("".join(buf));n+=1;buf=[];size=0
        buf.append(s);size+=len(s)
    if buf:(OUT/(name+"-%02d.jsonl"%n)).write_text("".join(buf))
def main():
    tree={}
    for entry in git("ls-tree","-r","-z",BASE).split(b"\0"):
        if entry:
            meta,p=entry.split(b"\t",1);tree[p.decode()]=meta.decode().split()[2]
    ui=[];wrappers=[];addons=[];migrations=[];license_rows=[]
    rpc=set(json.loads(l)["name"] for l in (ROOT/"audit/runtime/rpc.jsonl").read_text().splitlines() if l.strip())
    for path,sha in tree.items():
        if path.startswith("interface/IBSng/inc/") and path.endswith(".php"):
            text=lines(path)
            for m in re.finditer(r"class\s+(\w+)\s+extends\s+\w+\s*\{(.*?)(?=^\s*class\s+\w+|\Z)",text,re.S|re.M):
                for call in re.finditer(r"parent::Request\s*\(\s*['\"]([^'\"]+)['\"]",m.group(2)):
                    wrappers.append(dict(path=path,sha=sha,line=text.count("\n",0,m.start())+1,cls=m.group(1),rpc=call.group(1),rpc_registered=call.group(1) in rpc))
    wmap=collections.defaultdict(list)
    for x in wrappers:wmap[x["cls"]].append(x["rpc"])
    for path,sha in tree.items():
        if (path.startswith(("interface/IBSng/","interface/smarty/templates/","interface/smarty/plugins/")) and path.endswith((".php",".tpl",".js"))):
            text=lines(path)
            params=hits(text,r"\$_(?:REQUEST|POST|GET|FILES|SESSION)\s*\[\s*['\"]([^'\"]+)['\"]")
            params+=hits(text,r"\b(?:requestVal|isInRequest|requestValOrDefault)\s*\(\s*['\"]([^'\"]+)['\"]")
            classes=hits(text,r"\bnew\s+([A-Za-z_]\w*)\s*\(")
            ui.append(dict(path=path,sha=sha,
                auth=values(hits(text,r"\bneedAuthType\s*\(\s*([A-Za-z_]\w*)")),
                permissions=values(hits(text,r"\b(?:canDo|needPerm|checkPerm)\s*\(\s*['\"]([^'\"]+)['\"]")),
                params=values(params),request_classes=values(classes),
                direct_rpc=sorted({n for _,c in classes for n in wmap[c]}),
                templates=values(hits(text,r"(?:->display\s*\(\s*|\{include\s+file\s*=\s*)['\"]([^'\"]+)['\"]")),
                includes=values(hits(text,r"(?:require|include)(?:_once)?\s*\(?\s*(?:\w+\s*\.\s*)?['\"]([^'\"]+)['\"]")),
                html_names=hits(text,r"<(?:input|select|textarea|button)\b[^>]*?\bname\s*=\s*['\"]?([^'\"\s>]+)"),
                smarty_names=hits(text,r"\{[A-Za-z_]\w*\b[^}\n]*?\bname\s*=\s*['\"]?([^'\"\s}]+)"),
                actions=values(hits(text,r"\b(?:href|action)\s*=\s*['\"]([^'\"]+)['\"]")),
                functions=hits(text,r"\bfunction\s+([A-Za-z_]\w*)\s*\("),
                error_keys=values(hits(text,r"['\"]([A-Z][A-Z0-9_]{3,})['\"]"))))
        if path.startswith("addons/") and not path.endswith((".pyc",".pyo")):
            text=lines(path)
            addons.append(dict(path=path,sha=sha,addon=path.split("/")[1],
                declarations=hits(text,r"^\s*(?:class|def|function)\s+([A-Za-z_]\w*)"),
                states=values(hits(text,r"(?:setState|nextState|changeState|gotoState)\s*\(\s*['\"]([^'\"]+)['\"]")),
                config_keys=hits(text,r"^\s*([A-Za-z_][\w.-]*)\s*="),
                rpc=sorted({name for name in rpc if name in text}),
                interpreter=text.splitlines()[0][:100] if text.startswith("#!") else None))
        if path.startswith("db/") and path.endswith(".sql"):
            text=lines(path)
            ops=hits(text,r"^\s*((?:CREATE|ALTER|DROP|INSERT|UPDATE|DELETE|SELECT|GRANT|REVOKE)\s+(?:\w+\s+)?[A-Za-z_][\w.]*)")
            migrations.append(dict(path=path,sha=sha,operations=ops))
    for p in sorted(ROOT.glob("audit/deep/license_candidates-*.jsonl")):
        for l in p.read_text().splitlines():
            r=json.loads(l); path=r["path"]; text=lines(path)
            markers=hits(text,r"^([^\n]*(?:copyright|licen[cs]e|redistribut|permission is hereby granted)[^\n]*)$")
            license_rows.append(dict(path=path,sha=tree[path],notice_lines=[x[0] for x in markers],notice_count=len(markers)))
    for k,rows in [("ui-contracts",ui),("php-rpc-wrappers",wrappers),("addon-contracts",addons),("sql-history",migrations),("license-anchors",license_rows)]:write(k,rows)
    result=dict(ui_files=len(ui),ui_control_occurrences=sum(len(r["html_names"])+len(r["smarty_names"]) for r in ui),php_rpc_wrappers=len(wrappers),unmatched_wrapper_rpc=sorted(set(x["rpc"] for x in wrappers if not x["rpc_registered"])),addons=len(set(x["addon"] for x in addons)),addon_files=len(addons),sql_files=len(migrations),sql_operations=sum(len(x["operations"]) for x in migrations),license_candidates=len(license_rows))
    (OUT/"source-review-summary.json").write_text(json.dumps(result,indent=2,sort_keys=True)+"\n")
    print(json.dumps(result,sort_keys=True))
if __name__=="__main__":main()
