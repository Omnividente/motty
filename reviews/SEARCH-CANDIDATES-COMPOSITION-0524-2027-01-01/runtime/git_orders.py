"""Run in a disposable directory; exercises actual git apply on one tracked path."""
import hashlib
import pathlib
import subprocess
import sys
import tempfile

base, keep, wrap, historical = [pathlib.Path(x).resolve() for x in sys.argv[1:]]
path = pathlib.Path("internal/workbench/settings_search.go")
patches = {"keep": keep, "wrap": wrap}
base_oid = "def6723682d45e66dc02b041cc83cfaeb14bc183"
combined_oid = "aff114920961611fa750a9df1a8bbfc8045c49d5"
single_oid = {"keep": "1756fabc2e65595e8660d57b738e60eea3cb485a",
              "wrap": "32c732574c5a364de87b1173177671875393589e"}
def git(d, *args, data=None, check=True):
    return subprocess.run(["git","-C",str(d),*args],input=data,capture_output=True,check=check)
for mode, flags, old in [
    ("plain", [], False), ("index", ["--index"], False),
    ("three-way-missing-old", ["--3way"], False),
    ("three-way-with-old", ["--3way"], True)]:
    for order in [("keep","wrap"),("wrap","keep")]:
        with tempfile.TemporaryDirectory() as td:
            d=pathlib.Path(td)
            git(d,"init","-q")
            p=d/path; p.parent.mkdir(parents=True); p.write_bytes(base.read_bytes())
            git(d,"add",str(path))
            assert git(d,"hash-object",str(path)).stdout.decode().strip()==base_oid
            if old:
                assert git(d,"hash-object","-w","--stdin",data=historical.read_bytes()).stdout.decode().startswith("e512f4d")
            for i,n in enumerate(order):
                r=git(d,"apply",*flags,"--whitespace=error-all",str(patches[n]),check=False)
                err=r.stderr.decode().strip()
                print(f"mode={mode} order={'+'.join(order)} apply={n} exit={r.returncode} stderr={err!r}")
                if r.returncode: raise SystemExit(f"apply failed: {mode} {order} {n}: {r.returncode}")
                expected=single_oid[n] if i==0 else combined_oid
                assert git(d,"hash-object",str(path)).stdout.decode().strip()==expected
                if flags:
                    assert git(d,"rev-parse",":"+str(path)).stdout.decode().strip()==expected
            else:
                print(f"RESULT mode={mode} order={'+'.join(order)} blob={combined_oid} sha256={hashlib.sha256(p.read_bytes()).hexdigest()}")
                # Independently removable by ordinary reverse application.
                for n in order:
                    git(d,"apply","--reverse","--whitespace=error-all",str(patches[n]))
                    expected=base_oid if n==order[1] else single_oid[order[1]]
                    assert git(d,"hash-object",str(path)).stdout.decode().strip()==expected
                print(f"REVERSE mode={mode} order={'+'.join(order)} ordinary_restores_base=true")
