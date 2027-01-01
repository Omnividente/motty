#!/usr/bin/env python3
"""Check this bounded reproduction's outputs, including intentional negative controls."""
from pathlib import Path
import re,sys
D=Path(sys.argv[1])
def req(cond,msg):
    if not cond: raise SystemExit(msg)
def get(run,rc,wantfail):
    req(int((D/(run+".exit")).read_text())==rc,run+": unexpected exit")
    text=(D/(run+".log")).read_text()
    seen=set(re.findall(r"^--- FAIL: ([^ ]+)",text,re.M))
    req(seen==set(wantfail),run+": unexpected failing top-level tests "+repr(seen))
    return text
for variant,rc in (("base",1),("keep",0)):
    t=get(variant+"-keep",rc,["TestRetentionSearchIndependentS3","TestKeepAuditLiveQuery"] if rc else [])
    req(len(re.findall(r"^    --- PASS: TestKeepAuditSecondWindow/",t,re.M))==8 and t.count("sync_keep_audit_test.go:231: fresh ")==18,"initial rendering controls")
    req(t.count("controls count=10 active=S3 inactive=Gist manual=true HTTP-dials=0 fake-SSH-dials=0")==2,"S3 controls")
    for lang in ("en","ru"):
        off,back=("true","false") if rc else ("false","true")
        req(f"unchanged query {lang}: after WebDAV→off menu={off} actual-row=false fresh-query=false; after local off→WebDAV menu={back} fresh-query=true" in t,"WebDAV cold query oracle")
    print(variant+": retention states and eight window changes verified")
for variant,rc in (("base",1),("tab",0)):
    t=get(variant+"-tab",rc,["TestQACyrillicSiblingTiming"] if rc else [])
    req("cold=true tabs=2" in t and "cold=false tabs=2" in t,"missing sibling observations")
    req("--- PASS: TestQAColdCyrillicCompletion " in t,"unique directory regression")
    disk=get(variant+"-disk",0,[])
    req(len(re.findall(r"^--- PASS: TestIndependentTabColdDisk ",disk,re.M))==3,"disk run count")
    pairs=get(variant+"-parity",rc,[]).splitlines()
    expected="cold index 0, residual 1; ready index 1, residual 0; DIFFER" if rc else "cold index 1, residual 0; ready index 1, residual 0; MATCH"
    req(pairs==[f"pair {n}: {expected}" for n in range(1,4)],"two-sibling disk results")
    if not rc:
        for name in ("IndependentTabColdGuards","IndependentTabColdWrap","IndependentTabSiblingEchoThenListing","IndependentSiblingBatchScope"):
            req(f"--- PASS: Test{name} " in t,"missing scoped controls")
    print(variant+": three paired sibling comparisons verified")
r=get("rdp",0,[])
req(r.count('action label="Свернуть" accessibility=true')==2 and r.count("windowed 1400x900 released=")==3,"RDP Russian UI")
for needle in ("UNSUPPORTED action absent","REFUSED request=1","RESTORE mode=capturing","RESTORE mode=released","— вернуть в Motty","— передать серверу"):
    req(needle in r,"missing RDP: "+needle)
q=get("quick-rdp",0,[])
req("context.Canceled after Close; no actual socket" in q,"RDP fake dial")
p=get("sftp-panel",0,[])
req(p.count('immediate language=ru fresh-text="Элементов: 1"')==2 and p.count("connections before/after language and refresh: 1/1")==2,"SFTP immediate count")
req(len(re.findall(r"^--- PASS: ",get("sftp-shared",0,[]),re.M))==6,"SFTP recovery group")
req(len(re.findall(r"^    --- PASS: TestDownloadsAndAListingOpenBesideEachOther/the_server_allows_one_channel_at_a_time ",get("sftp-ordered",0,[]),re.M))==5,"SFTP ordered count")
print("RDP and SFTP scoped controls verified")
