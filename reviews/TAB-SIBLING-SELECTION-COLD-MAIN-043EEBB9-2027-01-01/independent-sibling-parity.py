#!/usr/bin/env python3
"""Compare two-Tab sibling selections in the actual verbose disk-test output."""
import re
import sys
from pathlib import Path
lines = Path(sys.argv[1]).read_text(encoding="utf-8").splitlines()
pat = re.compile(r'REVIEW siblings_two_(cold|ready): .*?; shell line=(.*?); sibling index=(\d+); residual=(\d+); chain=(true|false); raw Tab=0; raw Enter=0$')
rows = {"cold": [], "ready": []}
for line in lines:
    m = pat.search(line)
    if m:
        rows[m[1]].append(m.groups()[1:])
if not rows["cold"] or len(rows["cold"]) != len(rows["ready"]):
    sys.exit("Missing paired cold/ready observations; cannot assess timing parity.")
mismatch = 0
for i, (cold, ready) in enumerate(zip(rows["cold"], rows["ready"]), 1):
    same = cold == ready
    mismatch += not same
    print(f"pair {i}: cold index {cold[1]}, residual {cold[2]}; ready index {ready[1]}, residual {ready[2]}; {'MATCH' if same else 'DIFFER'}")
sys.exit(int(bool(mismatch)))
