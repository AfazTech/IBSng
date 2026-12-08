#!/usr/bin/env python3
"""Measure a conservative statement-coverage union for P01's new Go code.

P01 introduces all modern runtime Go files relative to the frozen legacy
baseline. Every instrumented runtime block is included. This is not a
line-by-line coverage metric or a test of later domain behavior.
"""
import argparse
import collections
import json
import pathlib
import re
import sys

MODULE = "github.com/AfazTech/IBSng/"
BLOCK = re.compile(r"^(.+):(\d+)\.(\d+),(\d+)\.(\d+) ([0-9]+) ([01])$")


def read_profile(path):
    blocks = {}
    with pathlib.Path(path).open(encoding="utf-8") as f:
        if f.readline().strip() != "mode: set":
            raise ValueError("coverage profile must use set mode")
        for line in f:
            match = BLOCK.fullmatch(line.strip())
            if not match:
                raise ValueError("invalid coverage block")
            file, sl, sc, el, ec, size, hit = match.groups()
            if not file.startswith(MODULE + "internal/") and not file.startswith(MODULE + "cmd/"):
                raise ValueError("unexpected source outside modern runtime")
            key = (file, int(sl), int(sc), int(el), int(ec))
            size = int(size)
            if size < 1:
                raise ValueError("invalid statement count")
            if key in blocks:
                raise ValueError("duplicate coverage block")
            if key[1:3] >= key[3:5]:
                raise ValueError("invalid block extent")
            blocks[key] = (size, int(hit))
    if not blocks:
        raise ValueError("empty coverage profile")
    return blocks


def combine(root, *integration):
    if not root:
        raise ValueError("empty root coverage")
    result = dict(root)
    for profile in integration:
        for key, (size, hit) in profile.items():
            if key not in result or result[key][0] != size:
                raise ValueError("integration profile does not match root source blocks")
            result[key] = (size, max(hit, result[key][1]))
    return result


def summarize(blocks):
    packages = collections.defaultdict(lambda: [0, 0])
    for key, (size, hit) in blocks.items():
        name = key[0].removeprefix(MODULE).rsplit("/", 1)[0]
        packages[name][0] += size * hit
        packages[name][1] += size
    covered = sum(v[0] for v in packages.values())
    total = sum(v[1] for v in packages.values())
    if not total:
        raise ValueError("empty statement set")
    return {
        "covered": covered,
        "total": total,
        "percent": round(covered * 100 / total, 4),
        "packages": {k: {"covered": a, "total": b, "percent": round(a * 100 / b, 4)}
                     for k, (a, b) in sorted(packages.items())},
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root")
    parser.add_argument("integration", nargs="+")
    parser.add_argument("--minimum", type=int, default=90, choices=range(90, 101))
    args = parser.parse_args()
    try:
        root = read_profile(args.root)
        profiles = [read_profile(p) for p in args.integration]
        result = summarize(combine(root, *profiles))
        result["minimum"] = args.minimum
        result["pass"] = result["covered"] * 100 >= args.minimum * result["total"]
        print(json.dumps(result, indent=2))
        return 0 if result["pass"] else 1
    except (OSError, ValueError) as exc:
        print(f"coverage gate: {exc}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
