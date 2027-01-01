#!/usr/bin/env python3
"""Run the independent source tests using disposable trees. No remote writes.

Usage: python3 independent_run.py PATH_TO_MOTTY_GIT PATH_TO_VIVA_GIT GO_BINARY
Requires Python >=3.12, Git, Go 1.26.12 and preloaded modules. No service is needed.
"""
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile

specs = [
    ("motty", "8b45c77618221322ac526837b56c6138925d946d", "75083b58471d02b34aba3b93e4285c1740a99b46", 4475),
    ("viva", "6a61d4d49743e54c1fdb3661f8f0f4f40a85cdf7", "ca038237794c8a3c8fa35a40cbed996cdd558f70", 4231),
]
repos = [Path(p).resolve() for p in sys.argv[1:3]]
if len(sys.argv) != 4:
    raise SystemExit(__doc__)
go = str(Path(sys.argv[3]).resolve())
base_env = dict(os.environ, GOTOOLCHAIN="local", GOWORK="off", GOPROXY="off")
if subprocess.check_output([go, "version"], env=base_env).split()[2] != b"go1.26.12":
    raise SystemExit("use Go 1.26.12")
with tempfile.TemporaryDirectory(prefix="motty-minimize-review-") as work:
    root = Path(work)
    for (name, rev, tree, count), repo in zip(specs, repos):
        git = ["git", "-C", str(repo)]
        if subprocess.check_output(git + ["rev-parse", rev + "^{tree}"]).decode().strip() != tree:
            raise SystemExit("unexpected " + name + " tree")
        archive = root / (name + ".tar")
        with archive.open("wb") as stream:
            subprocess.run(git + ["archive", "--format=tar", rev], stdout=stream, check=True)
        dst = root / name
        dst.mkdir()
        with tarfile.open(archive, "r:") as tf:
            members = tf.getmembers()
            if sum(m.isfile() for m in members) != count or any(not(m.isfile() or m.isdir()) for m in members):
                raise SystemExit("unexpected archive for " + name)
            tf.extractall(dst, filter="data")
    dest = root / "motty" / "internal" / "workbench" / "qa_independent_delay_test.go"
    if dest.exists():
        raise SystemExit("unexpected duplicate fixture")
    shutil.copyfile(Path(__file__).with_name("independent_delay_test.go"), dest)
    goenv = dict(base_env, XDG_CONFIG_HOME=str(root / "config"))
    cmd = [go, "test", "-p=1", "-count=1", "-v", "./internal/workbench",
           "-run", "^TestIndependentRDPMinimizeNotification$"]
    subprocess.run(cmd, cwd=root/"motty", env=goenv, check=True)
    stock = [go, "test", "-p=1", "-count=1", "-v", "./cmd/motty", "-run",
             "^Test(SupportsFullscreenMinimize|MainWindowKeepsItsMinimumAndIgnoresAMinimizedFrame)$"]
    raise SystemExit(subprocess.run(stock, cwd=root/"motty", env=goenv).returncode)
