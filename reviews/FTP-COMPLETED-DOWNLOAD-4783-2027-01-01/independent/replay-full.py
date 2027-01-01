"""Offline full-package verification. Requires local Git objects, a warm Go cache, and Go 1.26.12."""
import argparse, os, pathlib, shutil, subprocess, tempfile
p=argparse.ArgumentParser()
p.add_argument("motty",type=pathlib.Path)
p.add_argument("viva",type=pathlib.Path)
p.add_argument("--go",default="go")
args=p.parse_args()
here=pathlib.Path(__file__).resolve().parent
with tempfile.TemporaryDirectory() as tmp:
    root=pathlib.Path(tmp)
    for source,name,commit in ((args.motty,"app","291a7263dba2f6a8f7a133f9b3473fc745351da1"),(args.viva,"viva","6db0e0fe750d7e4006015565744eee84a626dc0b")):
        dest=root/name
        # --no-local deliberately does not inherit local working changes or untracked test files.
        subprocess.run(["git","clone","-q","--no-local","--no-checkout",str(source.resolve()),str(dest)],check=True)
        subprocess.run(["git","-C",str(dest),"checkout","-q","--detach",commit],check=True)
        assert subprocess.check_output(["git","-C",str(dest),"rev-parse","HEAD"],text=True).strip()==commit
    target=root/"app"/"internal"/"sftpclient"
    for name in ("completion_test.go","target_test.go"):
        dest=target/("zz_review_"+name)
        if dest.exists(): raise ValueError("fixture path already occupied")
        shutil.copyfile(here/name,dest)
    env={**os.environ,"GOWORK":"off","GOPROXY":"off","GOSUMDB":"off","GOTOOLCHAIN":"local","GOMAXPROCS":"2"}
    subprocess.run([args.go,"test","-mod=readonly","-p=1","-count=1","-run","^TestCandidate(CompletionContract|LocalPublish)$","-v","./internal/sftpclient"],cwd=root/"app",env=env,check=True)
