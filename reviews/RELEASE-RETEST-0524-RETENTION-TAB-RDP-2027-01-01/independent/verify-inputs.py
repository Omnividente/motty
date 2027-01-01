"""Audit the main wrapper's exported/tagged source trees, including expected test overlays."""
from pathlib import Path
import tempfile,hashlib,subprocess,sys,stat,os
app,viva,h,harness,w=map(lambda x:Path(x).resolve(),sys.argv[1:6])
a="eb0f2c2e6646eaa3188e3a43a61d561ee0b74ef9";v="72b651cce754c19fa4b7e62de4743ed5e58e10f0";p="35775af796ab6434071eb3d11fe4287208d52dad"
def git(repo,*args): return subprocess.check_output(["git","-C",repo,*args])
def blob(b): return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def tree(repo,rev):
    out={}
    for l in git(repo,"ls-tree","-rz","--full-tree",rev).split(b"\0"):
        if not l: continue
        i,n=l.split(b"\t",1);mode,kind,sha=i.decode().split()
        assert kind=="blob";out[os.fsdecode(n)]=(mode,sha)
    return out
def check(root,truth):
    for n,(mode,sha) in truth.items():
        f=root/n; b=os.fsencode(os.readlink(f)) if f.is_symlink() else f.read_bytes()
        mode2="120000" if f.is_symlink() else "100755" if f.stat().st_mode & 0o111 else "100644"
        assert sha==blob(b) and mode==mode2,n
def patched(target,patch,expect):
    with tempfile.TemporaryDirectory() as tmp:
        tmp=Path(tmp)
        for n in target:
            f=tmp/n; f.parent.mkdir(parents=True,exist_ok=True);f.write_bytes(git(app,"show",a+":"+n))
        subprocess.run(["git","apply","--whitespace=error-all","-"],input=git(h,"show",p+":"+patch),cwd=tmp,check=True)
        for n in target: expect[n]=(expect[n][0],blob((tmp/n).read_bytes()))
check(w/"viva",tree(viva,v))
P="reviews/"; K=P+"SYNC-KEEP-SEARCH-MAIN-1FA71F-2027-01-01/"; T=P+"TAB-SIBLING-SELECTION-COLD-MAIN-043EEBB9-2027-01-01/"
def find_prefix(prefix):
    return next(k.split("/")[1]+"/" for k in tree(h,p) if k.startswith(P+prefix))
O=P+find_prefix("RELEASE-RETEST-4441-4434-4435-4218-");R=P+find_prefix("RDP-FULLSCREEN-MINIMIZE-2551-MAIN-")
for variant in ["base","keep","tab"]:
    expect=tree(app,a)
    if variant=="base": patched(["internal/sftpclient/subsystem_test.go"],O+"fixtures/schedule.patch",expect)
    if variant=="keep": patched(["internal/workbench/settings_search.go"],K+"patches/sync-keep-search.patch",expect)
    if variant=="tab": patched(["internal/workbench/completion.go","internal/workbench/completion_path.go"],T+"runtime/cold-directory-siblings.patch",expect)
    check(w/variant,expect)
    sources=[K+"tests/retain_public_independent_test.go",K+"tests/sync_keep_audit_test.go",T+"runtime/qa_cold_directory_test.go",T+"runtime/qa_sibling_timing_test.go",T+"independent_disk_test.go"]
    if variant=="base":sources.extend([R+"runtime/qa_monitor_minimize_test.go",R+"independent_delay_test.go",O+"fixtures/sftp_items_locale_observation_test.go",O+"fixtures/zz_review_quickconnect_isolated_test.go"])
    if variant=="tab":sources.extend([T+"independent_guards_test.go",T+"independent-scope_test.go"])
    aliases={"independent_guards_test.go":"qa_independent_guard_test.go","independent-scope_test.go":"qa_independent_scope_test.go"}
    added={}
    for s in sources:
        name=Path(s).name; dest="internal/workbench/"+aliases.get(name,name)
        added[dest]=git(h,"show",p+":"+s)
    if variant=="base":added["internal/workbench/qa_release24_strip_test.go"]=(harness/"qa_release24_strip_test.go").read_bytes()
    for n,b in added.items():assert (w/variant/n).read_bytes()==b,n
    extras={str(f.relative_to(w/variant)) for f in (w/variant).rglob("*.go")}-expect.keys()
    assert extras==set(added),extras^set(added)
    print(f"{variant}: {len(expect)} recorded app paths checked against tag plus named overlay; {len(added)} added Go fixtures verified")
print(f"Viva: {len(tree(viva,v))} blobs and modes on exact release pin")
