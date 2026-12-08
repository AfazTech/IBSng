#!/usr/bin/env python3
"""P01 source-bound static review. Does not execute legacy code or certify parity."""
import argparse
import collections
import hashlib
import io
import json
import pathlib
import re
import subprocess
import tarfile
import tokenize

BASE = "3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
AUDIT = "b3d0716d91a1db0347910025c5c17b9d4840f19e"
HANDOFF = "eab568e5fb3097a468664f74b2d9e45dbd17bec20ea9ab67b86ebdf0062d5036"
COUNTS = {"named": 48, "prior": 75, "python-symbol": 602, "path": 165}


def check(condition, message):
    if not condition:
        raise ValueError(message)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def git(repo, *args, data=None):
    return subprocess.check_output(["git", "-C", str(repo), *args], input=data)


def tree(repo, revision, prefix=None):
    args = ["ls-tree", "-r", "-l", "-z", revision]
    if prefix:
        args += ["--", prefix]
    result = {}
    for entry in git(repo, *args).split(b"\0"):
        if not entry:
            continue
        meta, name = entry.split(b"\t", 1)
        mode, kind, oid, size = meta.decode().split()
        if kind == "blob":
            result[name.decode()] = (oid, int(size))
    return result


def blobs(repo, objects):
    keys = sorted(set(objects))
    raw = git(repo, "cat-file", "--batch", data=("".join(key+"\n" for key in keys)).encode())
    stream = io.BytesIO(raw)
    result = {}
    for key in keys:
        oid, kind, size = stream.readline().decode().split()
        check(oid == key and kind == "blob", "object ID mismatch")
        b = stream.read(int(size))
        check(stream.read(1) == b"\n", "batch framing")
        check(hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()==key, "blob hash mismatch")
        result[key] = b
    check(not stream.read(), "batch suffix")
    return result


def tokens_for(source):
    try:
        # Python 2 syntax is lexed, not executed or interpreted as Python 3.
        return list(tokenize.generate_tokens(io.StringIO(source.expandtabs(8)).readline))
    except (tokenize.TokenError, IndentationError, SyntaxError):
        return None


def suite(lines, tokens, start):
    """Find actual declaration extent; explicitly flag fallback on lexical failure."""
    try:
        i = next(i for i,t in enumerate(tokens) if t.start[0]==start and t.type==tokenize.NAME and t.string=="def")
        depth = 0
        for j in range(i+1,len(tokens)):
            t=tokens[j]
            if t.type==tokenize.OP:
                if t.string in "([{": depth+=1
                elif t.string in ")]}": depth-=1
                elif t.string==":" and depth==0: break
        k=j+1
        while tokens[k].type in (tokenize.COMMENT,tokenize.NL): k+=1
        if tokens[k].type==tokenize.NEWLINE:
            k+=1
            while tokens[k].type in (tokenize.COMMENT,tokenize.NL): k+=1
            check(tokens[k].type==tokenize.INDENT, "missing suite")
            level=1
            last=k
            for z in range(k+1,len(tokens)):
                t=tokens[z]
                if t.type==tokenize.INDENT: level+=1
                elif t.type==tokenize.DEDENT:
                    level-=1
                    if level==0: break
                elif t.type not in (tokenize.NL,tokenize.NEWLINE,tokenize.COMMENT): last=z
            end=tokens[last].end[0]
        else:
            while tokens[k].type not in (tokenize.NEWLINE,tokenize.ENDMARKER): k+=1
            end=tokens[k].start[0]
        return end,"tokenized",tokens[i:z] if 'z' in locals() else tokens[i:k]
    except (TypeError,StopIteration,IndexError,ValueError):
        indent=len(lines[start-1].expandtabs(8))-len(lines[start-1].expandtabs(8).lstrip())
        end=len(lines)
        for i in range(start,len(lines)):
            line=lines[i].expandtabs(8)
            if line.strip() and not line.lstrip().startswith("#") and len(line)-len(line.lstrip())<=indent:
                end=i
                break
        return end,"indentation-fallback-review-needed",[]


def body_facts(tokens):
    sig=[t for t in tokens if t.type not in (tokenize.COMMENT,tokenize.NL,tokenize.NEWLINE,tokenize.INDENT,tokenize.DEDENT)]
    calls=set()
    control=collections.Counter()
    for i,t in enumerate(sig):
        if t.type!=tokenize.NAME: continue
        if t.string in ("return","raise","except","if","for","while","finally","assert","yield","try"):
            control[t.string]+=1
        if i+1<len(sig) and sig[i+1].string=="(" and (i==0 or sig[i-1].string not in ("def","class")) and t.string not in ("if","while","return","raise","assert"):
            name=t.string
            j=i-1
            while j>=1 and sig[j].string=="." and sig[j-1].type==tokenize.NAME:
                name=sig[j-1].string+"."+name
                j-=2
            calls.add(name)
    return sorted(calls),dict(sorted(control.items()))


def run(args):
    input_data=args.handoff.read_bytes()
    check(sha(input_data)==HANDOFF,"handoff hash mismatch")
    rows=[r for r in map(json.loads,input_data.splitlines()) if "P01" in r["phases"]]
    check(collections.Counter(r["kind"] for r in rows)==COUNTS,"kind count")
    check(len({r["id"] for r in rows})==890,"duplicate IDs")
    notes=json.loads(args.notes.read_text())
    check(set(notes["named"])=={r["id"] for r in rows if r["kind"]=="named"},"named notes mismatch")
    cfg={key:group for group,keys in notes["configGroups"].items() for key in keys}
    baseline=tree(args.repo,BASE)
    required={s["path"]:s["sha"] for r in rows for s in r["sources"]}
    check(len(required)==172,"source path count")
    for p,oid in required.items():
        check(p in baseline and baseline[p][0]==oid,"pinned source mismatch "+p)
    suffixes=(".py",".php",".sql",".sh",".conf",".inc",".html",".tpl",".txt",".xml")
    text_paths={p:oid for p,(oid,n) in baseline.items() if p.endswith(suffixes) and n<=2_000_000}
    all_data=blobs(args.repo,list(required.values())+list(text_paths.values()))
    texts={p:all_data[oid].decode("utf-8",errors="replace") for p,oid in text_paths.items() if b"\0" not in all_data[oid]}
    for p,oid in required.items():
        if p.endswith((".py",".sql")):
            texts[p]=all_data[oid].decode("utf-8",errors="replace")
    names={r["evidence"]["contract"]["symbol"].split(".")[-1] for r in rows if r["kind"]=="python-symbol"}|set(cfg)
    refs={n:[] for n in names}
    word=re.compile(r"[A-Za-z_][A-Za-z_0-9]*")
    for p,s in sorted(texts.items()):
        for no,line in enumerate(s.splitlines(),1):
            for name in set(word.findall(line)) & names: refs[name].append((p,no))
    token_cache={p:tokens_for(texts[p]) for p in {r["sources"][0]["path"] for r in rows if r["kind"]=="python-symbol"}}
    aud=tree(args.repo,AUDIT,"docs/modernization/audit/bytecode")
    recompile={}
    for p in aud:
        if "/recompile-catalog-" in p:
            for rec in map(json.loads,git(args.repo,"show",AUDIT+":"+p).splitlines()): recompile[rec["path"]]=rec
    result=[]
    for r in rows:
        kind=r["kind"]
        sources=r["sources"]
        p=sources[0]["path"]
        b=all_data[sources[0]["sha"]]
        fam=notes["families"].get(p)
        out={"id":r["id"],"kind":kind,"owner":r["owner"],"phases":r["phases"],"source_paths":[s["path"] for s in sources],"source_sha":[s["sha"] for s in sources],"legacy_ids":r["feature_ids"],"verified":False}
        if kind=="named":
            note=notes["named"][r["id"]]
            out.update({"review":"SOURCE_CHARACTERIZED_PENDING_TEST","symbol":r["evidence"].get("symbol",""),"observation":note[0],"target_acceptance":note[1]})
        elif kind=="prior":
            key=r["id"].rsplit(":",1)[1]
            check(key in cfg,"unmapped config key "+key)
            lines=[i for i,line in enumerate(texts[p].splitlines(),1) if re.search(r"\b"+re.escape(key)+r"\b",line)]
            check(lines,"missing config key "+key+" "+p)
            out.update({"review":"STATIC_CONFIG_MAPPED_PENDING_TEST","setting":key,"group":cfg[key],"source_lines":lines,"candidate_reference_count":len(refs[key]),"candidate_reference_files":len({a for a,n in refs[key]}),"reference_sample":refs[key][:10]})
        elif kind=="python-symbol":
            check(fam is not None,"missing family "+p)
            ev=r["evidence"]
            name=ev["contract"]["symbol"]
            start=ev["line"]
            lines=texts[p].splitlines(keepends=True)
            check(re.search(r"\bdef\s+"+re.escape(name.split(".")[-1])+r"\s*\(",lines[start-1]),"declaration mismatch "+r["id"])
            end,method,ts=suite(lines,token_cache[p],start)
            check(end>=start,"invalid span")
            candidate=[v for v in refs[name.split(".")[-1]] if v!=(p,start)]
            calls,control=body_facts(ts)
            out.update({"review":"STATIC_SYMBOL_SCREENED_PENDING_SEMANTICS","symbol":name,"span":[start,end],"span_method":method,"body_sha256":sha("".join(lines[start-1:end]).encode()),"family":fam[0],"calls":calls,"control":control,"candidate_reference_count":len(candidate),"candidate_reference_files":len({a for a,n in candidate}),"reference_sample":candidate[:4]})
        else:
            category=r["evidence"]["category"]
            out.update({"category":category,"reuse":r["evidence"]["reuse"],"bytes":len(b)})
            if category=="bytecode":
                rec=recompile.get(p)
                check(rec is not None,"missing bytecode evidence "+p)
                out.update({"review":"REFERENCE_CANDIDATE_MATCHED" if rec["match"] else "BYTECODE_DRIFT_PENDING_REVIEW","source_counterpart":rec["source"],"fingerprint_match":rec["match"],"comparison_mode":rec["mode"],"changed_symbols":rec["changed"],"original_only":rec["original_only"],"source_only":rec["source_only"]})
            elif p.endswith(".tar.bz2"):
                with tarfile.open(fileobj=io.BytesIO(b),mode="r:bz2") as tf:
                    files=[m for m in tf.getmembers() if m.isfile()]
                    matches=[]
                    unmatched=[]
                    for m in files:
                        name=m.name
                        while name.startswith("./"): name=name[2:]
                        target="core/"+name
                        if target in baseline:
                            data=tf.extractfile(m).read()
                            target_data=git(args.repo,"show",BASE+":"+target)
                            matches.append({"member":name,"target":target,"identical":data==target_data})
                        elif "/.svn/" not in name:
                            unmatched.append(name)
                    check(matches,"archive compare empty")
                out.update({"review":"ARCHIVE_REFERENCE_CANDIDATE","archive_members":len(files),"archive_mapped":len(matches),"archive_identical":sum(x["identical"] for x in matches),"archive_mappings":matches,"unmatched_nonmetadata":unmatched})
            elif p.endswith("/__init__.py") and not b.strip():
                out.update({"review":"EMPTY_PACKAGE_MARKER_REFERENCE_CANDIDATE"})
            else:
                fam=fam or (notes["families"].get("core/defs_lib/defs_defaults.py") if p.endswith("def_defaults.sql") else None)
                check(fam is not None,"unmapped source path "+p)
                out.update({"review":"SOURCE_PATH_SCREENED_PENDING_SEMANTICS","family":fam[0],"observation":fam[1],"target_acceptance":fam[2],"symbol_count":sum(x["kind"]=="python-symbol" and x["sources"][0]["path"]==p for x in rows)})
        result.append(out)
    check(len(result)==890 and {x["id"] for x in result}=={x["id"] for x in rows},"lossy review")
    args.output.mkdir(parents=True,exist_ok=False)
    manifest={}
    for kind in COUNTS:
        subset=[x for x in result if x["kind"]==kind]
        for offset in range(0,len(subset),75):
            filename=kind+"-"+str(offset//75).zfill(2)+".jsonl"
            chunk=subset[offset:offset+75]
            data="".join(json.dumps(x,sort_keys=True,ensure_ascii=True,separators=(",",":"))+"\n" for x in chunk).encode()
            (args.output/filename).write_bytes(data)
            manifest[filename]={"rows":len(chunk),"sha256":sha(data),"bytes":len(data)}
    summary={"baseline":BASE,"audit":AUDIT,"handoff_sha256":HANDOFF,"notes_sha256":sha(args.notes.read_bytes()),"records":len(result),"source_paths":len(required),"indexed_text_paths":len(texts),"kinds":COUNTS,"review_states":dict(collections.Counter(x["review"] for x in result)),"symbol_span_methods":dict(collections.Counter(x["span_method"] for x in result if x["kind"]=="python-symbol")),"config_distinct_keys":len({x["setting"] for x in result if x["kind"]=="prior"}),"bytecode_drift":[x["source_paths"][0] for x in result if x["review"]=="BYTECODE_DRIFT_PENDING_REVIEW"],"unverified":890,"manifest":manifest}
    (args.output/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
    print(json.dumps(summary,sort_keys=True))


if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--repo",type=pathlib.Path,required=True)
    p.add_argument("--handoff",type=pathlib.Path,required=True)
    p.add_argument("--notes",type=pathlib.Path,required=True)
    p.add_argument("--output",type=pathlib.Path,required=True)
    run(p.parse_args())
