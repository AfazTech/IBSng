#!/usr/bin/env python3
"""Read-only inventory of a pinned Git tree. Never imports legacy code."""
import argparse
import collections
import json
from pathlib import Path, PurePosixPath
import re
import subprocess

def git(*args):
    return subprocess.check_output(["git", *args])

def inventory(ref):
    rows = []
    for item in git("ls-tree", "-r", "-z", "--long", ref).split(b"\0"):
        if not item:
            continue
        meta, name = item.split(b"\t", 1)
        mode, kind, oid, size = meta.decode("ascii").split()
        rows.append(dict(path=name.decode("utf-8", "surrogateescape"),
                         mode=mode, type=kind, sha=oid,
                         size=int(size) if size != "-" else None))
    if len({r["path"] for r in rows}) != len(rows):
        raise ValueError("Duplicate path in tree")
    return rows

def candidates(rows):
    # Lexical candidates only. Comments, strings, dynamic registration, and
    # multiline constructs can cause false positives/negatives. Review manually.
    out = []
    patterns = {
        "rpc_registration": re.compile(r'\.registerHandlerMethod\(\s*["\']([^"\']+)["\']'),
        "python_definition": re.compile(r'^\s*(?:def|class)\s+([A-Za-z_]\w*)', re.M),
        "sql_table": re.compile(r'\bCREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([\w."]+)', re.I),
        "php_function": re.compile(r'\bfunction\s+&?\s*([A-Za-z_]\w*)\s*\(', re.I),
    }
    for row in rows:
        path = row["path"]
        if row["type"] != "blob" or row["mode"] == "120000":
            continue
        ext = PurePosixPath(path).suffix.lower()
        kinds = {".py": ("rpc_registration", "python_definition"),
                 ".sql": ("sql_table",), ".php": ("php_function",)}.get(ext, ())
        if not kinds:
            continue
        source = git("cat-file", "blob", row["sha"]).decode("utf-8", "replace")
        for kind in kinds:
            for match in patterns[kind].finditer(source):
                out.append(dict(path=path, sha=row["sha"], kind=kind,
                                name=match.group(1),
                                line=source.count("\n", 0, match.start(1)) + 1,
                                status="CANDIDATE"))
    return out

def write_jsonl(path, rows):
    with path.open("w", encoding="utf-8") as file:
        for row in rows:
            file.write(json.dumps(row, ensure_ascii=True) + "\n")

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ref", required=True, help="Pinned Git commit")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    ref = git("rev-parse", "--verify", args.ref + "^{commit}").decode().strip()
    rows = inventory(ref)
    found = candidates(rows)
    args.output.mkdir(parents=True, exist_ok=True)
    write_jsonl(args.output / "baseline-paths.jsonl", rows)
    write_jsonl(args.output / "source-candidates.jsonl", found)
    summary = dict(baseline=ref, files=len(rows),
                   bytes=sum(x["size"] or 0 for x in rows),
                   top_level=dict(collections.Counter(x["path"].split("/")[0] for x in rows)),
                   extensions=dict(collections.Counter(PurePosixPath(x["path"]).suffix.lower() or "[none]" for x in rows)),
                   candidate_counts=dict(collections.Counter(x["kind"] for x in found)))
    (args.output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(summary, sort_keys=True))

if __name__ == "__main__":
    main()
