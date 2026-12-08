"""Collect notices for the Go dependencies selected by a Netrix build."""
import argparse
import os
from pathlib import Path
import subprocess


def output(*args):
    return subprocess.check_output(args, text=True, env=dict(os.environ, CGO_ENABLED="0")).strip()


def build_notices():
    root = Path(output("go", "env", "GOROOT"))
    version = output("go", "version")
    deps = set(output("go", "list", "-deps", "-tags", "netrix_ui", "./cmd/netrix").splitlines())
    paths = {root / "LICENSE", root / "PATENTS"}
    if "time/tzdata" in deps:
        paths.add(root / "lib/time/README")
    for package in sorted(deps):
        if not package.startswith("vendor/"):
            continue
        directory = root / "src" / package
        for parent in (directory, *directory.parents):
            if parent == root / "src/vendor":
                raise ValueError(f"No Go distribution license found for {package}")
            if (parent / "LICENSE").is_file():
                paths.add(parent / "LICENSE")
                if (parent / "PATENTS").is_file():
                    paths.add(parent / "PATENTS")
                break
    sections = [f"Netrix Go dependency notices\n{version} (CGO disabled)"]
    for path in sorted(paths):
        sections.append(f"Go distribution: {path.relative_to(root).as_posix()}\n\n{path.read_text(encoding='utf-8').rstrip()}")
    return "\n\n".join(sections) + "\n"


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("output", type=Path)
    args = cli.parse_args()
    args.output.write_text(build_notices(), encoding="utf-8", newline="\n")
