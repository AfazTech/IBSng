#!/usr/bin/env python3
"""Materialize the frozen P01 queue without implying semantic review."""
import argparse
import collections
import hashlib
import json
from pathlib import Path

EXPECTED_SHA256 = "eab568e5fb3097a468664f74b2d9e45dbd17bec20ea9ab67b86ebdf0062d5036"
EXPECTED_COUNT = 890


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("handoff", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    data = args.handoff.read_bytes()
    if hashlib.sha256(data).hexdigest() != EXPECTED_SHA256:
        raise SystemExit("Frozen P00 handoff hash mismatch")
    rows = [json.loads(line) for line in data.splitlines()]
    selected = [row for row in rows if "P01" in row["phases"]]
    if len(selected) != EXPECTED_COUNT or len({row["id"] for row in selected}) != EXPECTED_COUNT:
        raise SystemExit("Unexpected P01 count or duplicate IDs")
    queue = [
        {
            "id": row["id"],
            "kind": row["kind"],
            "owner": row["owner"],
            "phases": row["phases"],
            "sources": row["sources"],
            "feature_ids": row["feature_ids"],
            "review_state": "PENDING_REVIEW",
        }
        for row in selected
    ]
    content = "".join(json.dumps(row, sort_keys=True, ensure_ascii=False) + "\n" for row in queue).encode("utf-8")
    # Exclusive creation prevents accidentally erasing review decisions.
    with args.output.open("xb") as stream:
        stream.write(content)
    print(json.dumps({
        "count": len(queue),
        "kinds": dict(collections.Counter(row["kind"] for row in queue)),
        "owners": dict(collections.Counter(row["owner"] for row in queue)),
        "sha256": hashlib.sha256(content).hexdigest(),
        "review_state": "PENDING_REVIEW",
    }, sort_keys=True))


if __name__ == "__main__":
    main()
