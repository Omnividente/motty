"""Check the Win7 release-note selector only; run: python3 check-note-selector.py /path/to/motty"""
import hashlib
from pathlib import Path
import subprocess
import sys

repo = Path(sys.argv[1])
main = "1644b5f93654cce3b242f66bb5debbe8ef9181a6"
tag = "eb0f2c2e6646eaa3188e3a43a61d561ee0b74ef9"
def read(ref, path):
    return subprocess.check_output(["git", "-C", str(repo), "show", f"{ref}:{path}"])

raw = read(main, "tools/release.sh")
blob = hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()
if blob != "5ba2cb7d9cdc332c38f45d4961d133e9994360c0":
    raise ValueError("unexpected source blob")
src = raw.decode().splitlines()
functions = [line for line in src if line.startswith(("win7_archive()", "win7_in_notes()"))]
if len(functions) != 2:
    raise ValueError("expected two single-line selectors")
cmd = "\n".join(functions + ["win7_in_notes 0.5.24"])
cases = [
    ("tag notes", read(tag, "docs/releases/0.5.24.md"), False),
    ("quoted versioned name", b"`motty-0.5.24-windows-amd64-win7.zip`", True),
    ("bare name", b"motty-0.5.24-windows-amd64-win7.zip", False),
    ("wrong version", b"`motty-0.5.25-windows-amd64-win7.zip`", False),
    ("standard package", b"`motty-0.5.24-windows-amd64.zip`", False),
]
for label, value, want in cases:
    rc = subprocess.run(["bash", "-c", cmd], input=value).returncode
    if rc not in (0, 1) or (rc == 0) != want:
        raise SystemExit(f"{label}: unexpected exit {rc}")
    print(f"{label}: PASS")
