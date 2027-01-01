"""Reproduce the two package runs. Supply local Git repositories with both objects.

Usage: python3 independent_run.py STABLE_GIT MAIN_GIT [GO]
Requires iconv, git, Go 1.26.12 and the pinned module dependencies in GOMODCACHE.
Only disposable source trees are written; GOPROXY=off prevents downloads.
"""
import json
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tarfile
import tempfile

refs = ("b49e1b1db90bb573614ca6dccaee7870c675b7a5", "c735cc6b835e44935d26e2a08cdffa44d39889ac")
if len(sys.argv) not in (3, 4):
    sys.exit(__doc__)
go = sys.argv[3] if len(sys.argv) == 4 else "go"
env = dict(os.environ, GOTOOLCHAIN="local", GOWORK="off", GOPROXY="off")
assert "go1.26.12 " in sp.check_output([go, "version"], env=env, text=True)
fixture = Path(__file__).with_name("independent_prefix_test.go")
expected = json.loads(Path(__file__).with_name("independent-observations.json").read_text())
for version, repo, ref in zip(("stable", "main"), sys.argv[1:3], refs):
    repo = str(Path(repo).resolve())
    git = ["git", "-C", repo]
    assert sp.check_output([*git, "rev-parse", ref + "^{commit}"], text=True).strip() == ref
    with tempfile.TemporaryDirectory() as td:
        root = Path(td)
        with sp.Popen([*git, "archive", ref], stdout=sp.PIPE) as archive:
            with tarfile.open(fileobj=archive.stdout, mode="r|") as tf:
                tf.extractall(root, filter="data")
            assert archive.wait() == 0
        shutil.copyfile(fixture, root / "internal/filecontent/independent_prefix_test.go")
        if version == "main":
            extra = fixture.with_name("independent_window_test.go")
            shutil.copyfile(extra, root / "internal/filecontent" / extra.name)
        run = sp.run([go, "test", "-count=1", "-p=1", "-v", "./internal/filecontent"],
                     env=env, cwd=root, stdout=sp.PIPE, stderr=sp.STDOUT, text=True)
        sys.stdout.write(run.stdout)
        if run.returncode:
            sys.exit(run.returncode)
        rows = [s.split("ROW ", 1)[1] for s in run.stdout.splitlines() if "ROW " in s]
        if rows != expected[version]:
            sys.exit("Result changed from the recorded fixture observations: " + ref)
        print(version, "13 recorded rows matched")
