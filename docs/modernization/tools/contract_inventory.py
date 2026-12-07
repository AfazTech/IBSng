#!/usr/bin/env python3
"""Static legacy contract inventory; never imports or executes legacy source."""
import argparse
import ast
import collections
import io
import json
import re
import subprocess
import tokenize
from pathlib import Path

def git(*args):
    return subprocess.check_output(["git", *args])

def calls(source, name):
    """Extract call argument text with balanced tokens; regex matches are candidates."""
    out = []
    for m in re.finditer(r"\b" + re.escape(name) + r"\s*\(", source):
        start = m.end() - 1
        tail = source[start:]
        depth = 0
        lines = tail.splitlines(keepends=True)
        try:
            for t in tokenize.generate_tokens(io.StringIO(tail).readline):
                if t.type != tokenize.OP:
                    continue
                if t.string in "([{":
                    depth += 1
                elif t.string in ")]}":
                    depth -= 1
                    if depth == 0:
                        end = sum(map(len, lines[:t.end[0]-1])) + t.end[1]
                        out.append((source.count("\n", 0, m.start())+1, tail[1:end-1].strip()))
                        break
        except (tokenize.TokenError, IndentationError):
            continue
    return out

def first_literal(args):
    m = re.match(r"""\s*(['"])(.*?)\1""", args, re.S)
    return m.group(2) if m else None

def method_blocks(source, name):
    lines = source.splitlines()
    result = []
    for i, line in enumerate(lines):
        m = re.match(r"^(\s*)def\s+" + re.escape(name) + r"\s*\(", line)
        if not m:
            continue
        indent = len(m.group(1).expandtabs(8))
        j = i+1
        while j < len(lines):
            nxt = lines[j]
            if nxt.strip() and not nxt.lstrip().startswith("#") and len(nxt)-len(nxt.lstrip()) <= indent and re.match(r"\s*(?:def |class |@|if __name__)", nxt):
                break
            j += 1
        result.append((i+1, "\n".join(lines[i:j])))
    return result

def inspect_python(path, sha, source):
    source = source.expandtabs(8)
    rows = []
    namespaces = [first_literal(x.split("self,",1)[1]) for _,x in calls(source,"Handler.__init__") if "self," in x]
    namespaces = sorted(set(x for x in namespaces if x))
    for line,args in calls(source,"registerHandlerMethod"):
        name = first_literal(args)
        if name is None:
            continue
        bodies = method_blocks(source,name)
        blocks = []
        for n,b in bodies:
            checks = {k:[v for _,v in calls(b,k)] for k in ("checkArgs","needAuthType","hasAuthType","canDo","hasPerm")}
            blocks.append(dict(line=n,checks={k:v for k,v in checks.items() if v}))
        rows.append(dict(kind="rpc",path=path,sha=sha,line=line,name=name,namespaces=namespaces,definitions=blocks))
    if path.startswith("core/admin/perms/"):
        for line,args in calls(source,"registerPerm"):
            name = first_literal(args)
            if name is None:
                continue
            desc = []
            for _,v in calls(source,"setDescription"):
                try:
                    value=ast.literal_eval(v)
                    if isinstance(value,str):
                        desc.append(" ".join(value.split()))
                except (ValueError,SyntaxError):
                    pass
            rows.append(dict(kind="permission",path=path,sha=sha,line=line,name=name,
                 registration=args,description=desc,
                 bases=re.findall(r"^\s*class\s+\w+\s*\(([^\n]+)\)\s*:",source,re.M),
                 dependencies=[v for _,v in calls(source,"addDependency")],
                 affected_pages=[v for _,v in calls(source,"addAffectedPage")]))
    if path.startswith("core/user/plugins/"):
        for k in ("getUserPluginManager().register","getAttributeManager().registerHandler",
                  "registerAttrUpdaterClass","registerAttrHolderClass","registerAttrSearcherClass"):
            for line,args in calls(source,k):
                rows.append(dict(kind="user_extension",path=path,sha=sha,line=line,name=k,registration=args))
    return rows

def scan(ref):
    rows = []
    for entry in git("ls-tree","-r","-z",ref).split(b"\0"):
        if not entry:
            continue
        meta,path = entry.split(b"\t",1)
        mode,kind,sha = meta.decode().split()
        path=path.decode("utf-8","surrogateescape")
        if kind!="blob" or mode=="120000":
            continue
        if not (path.startswith("core/") and path.endswith(".py") or path.startswith("db/") and path.endswith(".sql")):
            continue
        source=git("cat-file","blob",sha).decode("utf-8","replace")
        if path.endswith(".py"):
            rows.extend(inspect_python(path,sha,source))
        else:
            for m in re.finditer(r'\bCREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([\w."]+)',source,re.I):
                rows.append(dict(kind="sql_table",path=path,sha=sha,line=source.count("\n",0,m.start(1))+1,name=m.group(1)))
    return rows

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ref",required=True)
    parser.add_argument("--output",required=True,type=Path)
    args=parser.parse_args()
    ref=git("rev-parse","--verify",args.ref+"^{commit}").decode().strip()
    rows=scan(ref)
    args.output.mkdir(parents=True,exist_ok=True)
    for kind in sorted({r["kind"] for r in rows}):
        (args.output/(kind+".jsonl")).write_text("".join(json.dumps(r,ensure_ascii=True,separators=(",",":"))+"\n" for r in rows if r["kind"]==kind),encoding="utf-8")
    print(json.dumps(dict(baseline=ref,counts=dict(collections.Counter(r["kind"] for r in rows)),
       rpc_unresolved=[(r["path"],r["name"]) for r in rows if r["kind"]=="rpc" and (len(r["namespaces"])!=1 or len(r["definitions"])!=1)]),sort_keys=True))

if __name__=="__main__":
    main()
