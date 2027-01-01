"""Independent observation oracle; the two baseline discrepancies are expected."""
from pathlib import Path
import re,sys
d=Path(sys.argv[1])
def need(value,context):
    if not value: raise SystemExit("Unexpected result: "+context)
def read(name,code):
    need(int((d/(name+".exit")).read_text())==code,name+" exit")
    return (d/(name+".log")).read_text()
shape={"S3":True,"clicked-stop":False,"configured-gist":False,"fresh-gist-control":False,"configured-gist-to-S3":True,"fresh-S3-control":True}
for v in ["base","keep"]:
    t=read(v+"-RetentionSearchIndependentS3",int(v=="base"))
    actual={}; lang=None
    for line in t.splitlines():
        m=re.match(r"=== RUN   TestRetentionSearchIndependentS3/(en|ru)$",line)
        if m: lang=m[1]
        m=re.search(r"stage=([\w-]+) expected=(true|false) menu=(true|false) row=(true|false)$",line)
        if m:
            # Failed t.Errorf repeats the t.Log observation. One per language and stage.
            value=tuple(x=="true" for x in m.groups()[1:]); key=(lang,m[1])
            need(actual.setdefault(key,value)==value,"contradictory repeated observation")
    need(set(actual)=={(l,k) for k in shape for l in ["en","ru"]},"missing search stage")
    correct=0
    for (_,stage),(expected,menu,row) in actual.items():
        w=shape[stage]
        stale=v=="base" and stage in ["clicked-stop","configured-gist","configured-gist-to-S3"]
        need(row==expected==w and menu==(not w if stale else w),stage)
        correct+=int(menu==w)
    need(t.count("controls count=10 active=S3 inactive=Gist manual=true HTTP-dials=0 fake-SSH-dials=0")==2,"control counts")
    print(f"{v}: menu agrees with row {correct}/12; local count and dial guards passed")
for v in ["base","tab"]:
    t=read(v+"-IndependentTabColdDisk",0)
    pairs=re.findall(r'REVIEW siblings_two_(cold|ready): .*?shell line="([^"]+)"; sibling index=(\d+); residual=(\d+); chain=false; raw Tab=0; raw Enter=0',t)
    need(len(pairs)==2 and len({p[0] for p in pairs})==2,"disk observations")
    for mode,line,idx,rem in pairs:
        wrong=v=="base" and mode=="cold"
        want_line='cd /qa/Проекты/Архив/' if wrong else r'cd /qa/Проекты/Черновики\\ 2027/'
        need((line,idx,rem)==(want_line,'0' if wrong else '1','1' if wrong else '0'),mode)
    print(f"{v}: cold and ready captures validated; zero raw Tab/Enter")
t=read("base-Release24RussianRDPStrip",0)
matches=re.findall(r'windowed 1400x900 released=(false|true) full="([^"]+)" oppositeCount=0',t)
got="Клавиатура на сервере · Ctrl+Alt+G — вернуть в Motty"
rel="Клавиатура в Motty · Ctrl+Alt+G — передать серверу"
need(matches==[("false",got),("true",rel),("false",got)],"RDP status strip")
t=read("base-IndependentRDPMinimizeNotification",0)
need(all("--- PASS: TestIndependentRDPMinimizeNotification/"+x in t for x in ["capturing","released","unsupported","refused"]),"RDP notification controls")
print("RDP: three windowed captions and four synthetic notification cases passed")
