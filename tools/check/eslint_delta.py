"""Compares two `eslint --format json` reports: the changed files at their baseline and as they are.

usage: eslint_delta.py <baseline.json> <current.json>

Fails when a file's count for a rule grows, and prints that rule's messages whose text now shows up
more often than at the baseline. A file without a baseline counts from zero.
"""

import json
import sys
from collections import Counter

# box_eslint in check.sh lints the baseline in /tmp/eslint-base and the checkout in /wotlk.
ROOTS = ("/tmp/eslint-base/", "/wotlk/")


def load(path):
    with open(path, encoding="utf-8") as f:
        report = json.load(f)
    files = {}
    for result in report:
        name = result["filePath"].replace("\\", "/")
        for root in ROOTS:
            if name.startswith(root):
                name = name[len(root):]
                break
        files[name] = result["messages"]
    return files


def rule(message):
    if message.get("ruleId"):
        return message["ruleId"]
    return "(parse error)" if message.get("fatal") else "(no rule)"


def main(argv):
    if len(argv) != 3:
        print(__doc__.strip(), file=sys.stderr)
        return 2
    baseline, current = load(argv[1]), load(argv[2])
    grown = 0
    for name in sorted(current):
        old = baseline.get(name, [])
        new = current[name]
        old_counts = Counter(rule(m) for m in old)
        new_counts = Counter(rule(m) for m in new)
        for r in sorted(new_counts):
            if new_counts[r] <= old_counts[r]:
                continue
            grown += 1
            print(f"{name}: {r} {old_counts[r]} -> {new_counts[r]}")
            old_texts = Counter(m["message"] for m in old if rule(m) == r)
            new_texts = Counter(m["message"] for m in new if rule(m) == r)
            for m in new:
                if rule(m) == r and new_texts[m["message"]] > old_texts[m["message"]]:
                    print(f"  {m.get('line', 0)}:{m.get('column', 0)}  {m['message']}")
    if grown:
        print(f"{grown} rule counts grew")
        return 1
    print(f"no new findings in {len(current)} files")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
