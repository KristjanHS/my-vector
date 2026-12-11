#!/usr/bin/env python3
"""Prints the README outcome-table figures from git history: python3 scripts/outcome_stats.py [REV]

An agent commit is a non-merge commit with a `Co-Authored-By: Claude` trailer. Figures are ratios
only: no commit counts, sizes or dates leave this script.
"""

import re
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
AGENT = re.compile(r"^co-authored-by:\s*claude\b", re.I | re.M)
REVERTS_SHA = re.compile(r"This reverts commit ([0-9a-f]{7,40})")
REVERT_SUBJECT = re.compile(r'^Revert "(.*)"$')
FIX = re.compile(r"^fix(\([^)]*\))?!?:", re.I)
REVIEW = re.compile(r"\breview\b", re.I)


def pct(n: int, d: int) -> str:
    p = 100 * n / d
    if n in (0, d):
        return f"{100 * n // d}%"
    return "under 1%" if p < 0.5 else "over 99%" if p >= 99.5 else f"{int(p + 0.5)}%"


def rows(rev: str = "HEAD") -> dict[str, str]:
    log = subprocess.run(
        ["git", "-C", str(REPO), "log", "--format=%H%x1f%P%x1f%s%x1f%B%x1e", rev],
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    commits = [c.strip("\n").split("\x1f") for c in log.split("\x1e") if c.strip()]
    shas = {s for _, _, _, body in commits for s in REVERTS_SHA.findall(body)}
    subjects = {m[1] for _, _, subj, _ in commits if (m := REVERT_SUBJECT.match(subj))}
    agent = [
        (h, s)
        for h, parents, s, body in commits
        if " " not in parents and AGENT.search(body)
    ]
    if not agent:
        return {}
    reverted = sum(
        1 for h, s in agent if s in subjects or any(h.startswith(x) for x in shas)
    )
    review_fixes = sum(1 for _, s in agent if FIX.match(s) and REVIEW.search(s))
    return {
        "Agent commits later reverted": pct(reverted, len(agent)),
        "Agent commits that fix a review finding": pct(review_fixes, len(agent)),
    }


if __name__ == "__main__":
    for label, value in rows(*sys.argv[1:2]).items():
        print(f"{label}: {value}")
