#!/usr/bin/env python3
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

"""Count published catalogue entries and refresh the marked README counts."""
import argparse
from collections import Counter
import json
from pathlib import Path
import re


MARKER = re.compile(r"(<!-- catalogue:([\w-]+) -->)([0-9 ,]+)(<!-- /catalogue -->)")


def totals(data):
    tools = [json.loads(file.read_text(encoding="utf-8")) for file in sorted((data / "tools").glob("*.json"))]
    if not tools:
        raise ValueError(f"No catalogue entries in {data / 'tools'}")
    sections = Counter(item["tool"]["section"] for item in tools)
    commands = [len(item["commands"]) for item in tools]
    return {
        **sections,
        "entries": len(tools),
        "commands": sum(commands),
        "sections": len(sections),
        "large-tools": sum(count >= 50 for count in commands),
        "recipes": len(list((data / "workflows").glob("*.json"))),
    }


def update_readmes(counts):
    updates = []
    for name, separator in [("README.md", ","), ("README.uz.md", " ")]:
        path = Path(name)
        text = path.read_text(encoding="utf-8")
        seen = set()

        def substitute(match):
            start, key, _, end = match.groups()
            seen.add(key)
            value = f"{counts.get(key, 0):,}".replace(",", separator)
            return f"{start}{value}{end}"

        output = MARKER.sub(substitute, text)
        if not {"entries", "commands", "sections", "large-tools"}.issubset(seen):
            raise ValueError(f"Catalogue count markers are missing from {name}")
        updates.append((path, text, output))

    for path, old, new in updates:
        if old != new:
            path.write_text(new, encoding="utf-8")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, default=Path("data"))
    parser.add_argument("--write-readmes", action="store_true")
    args = parser.parse_args()
    counts = totals(args.data)
    if args.write_readmes:
        update_readmes(counts)
    print("{entries:,} catalogue entries, {commands:,} commands in {sections:,} sections".format(**counts))


if __name__ == "__main__":
    main()
