#!/usr/bin/env python3
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

"""Build the catalogue changelog from a release tag and the working data/."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile


def git(*arguments):
    return subprocess.check_output(["git", *arguments], text=True)


def command_map(document):
    return {command["id"]: command for command in document.get("commands", [])}


def changes(previous, data):
    old_files = set(git("ls-tree", "-r", "--name-only", previous, "data/tools").splitlines())
    new_files = {f"data/tools/{p.name}": p for p in (data / "tools").glob("*.json")}
    for name in sorted(old_files | new_files.keys()):
        if not name.endswith(".json"):
            continue
        before = json.loads(git("show", f"{previous}:{name}")) if name in old_files else {}
        after = json.loads(new_files[name].read_text(encoding="utf-8")) if name in new_files else {}
        if before == after:
            continue
        old, new = command_map(before), command_map(after)
        yield {
            "slug": Path(name).stem,
            "name": (after or before)["tool"]["name"],
            "kind": "edited" if before and after else "added" if after else "removed",
            "commands_added": len(new.keys() - old.keys()),
            "commands_removed": len(old.keys() - new.keys()),
            "commands_edited": sum(old[k] != new[k] for k in old.keys() & new.keys()),
            "install_changed": before.get("tool", {}).get("install", []) != after.get("tool", {}).get("install", []),
        }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("previous")
    parser.add_argument("version")
    parser.add_argument("--data", type=Path, default=Path("data"))
    args = parser.parse_args()
    previous = git("rev-parse", "--verify", "--end-of-options", f"{args.previous}^{{commit}}").strip()
    payload = {"previous": args.previous, "version": args.version, "tools": list(changes(previous, args.data))}
    target = args.data / "catalogue-changes.json"
    file = tempfile.NamedTemporaryFile(dir=target.parent, mode="w", encoding="utf-8", delete=False)
    try:
        with file:
            json.dump(payload, file, indent=2, ensure_ascii=False)
            file.write("\n")
        os.replace(file.name, target)
    finally:
        Path(file.name).unlink(missing_ok=True)


if __name__ == "__main__":
    main()
