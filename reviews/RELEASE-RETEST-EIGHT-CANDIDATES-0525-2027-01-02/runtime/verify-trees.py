#!/usr/bin/env python3
"""Verify all git archive members (bytes and executable/link modes); allow named test fixtures only."""
import hashlib, os, stat, subprocess, sys
from pathlib import Path
src,rev,root=sys.argv[1:4]; root=Path(root)
rows=subprocess.check_output(['git','-C',src,'ls-tree','-r','-z',rev]).split(b'\0')
expected=set()
for v in rows:
    if not v: continue
    head,raw=v.split(b'\t',1); mode,kind,oid=head.decode().split()
    if kind!='blob': raise ValueError(f'not a blob: {kind}')
    rel=os.fsdecode(raw); p=root/rel; expected.add(rel)
    s=p.lstat()
    actual='120000' if stat.S_ISLNK(s.st_mode) else ('100755' if (s.st_mode&0o111) else '100644') if stat.S_ISREG(s.st_mode) else '?'
    assert mode==actual,(rel,mode,actual)
    data=os.fsencode(os.readlink(p)) if actual=='120000' else p.read_bytes()
    assert hashlib.sha1(b'blob '+str(len(data)).encode()+b'\0'+data).hexdigest()==oid,rel
fixtures=set()
if len(sys.argv)>4:
    for line in Path(sys.argv[4]).read_text().splitlines():
        sha,path=line.split('  ',1); rel='internal/workbench/'+Path(path).name
        assert hashlib.sha256((root/rel).read_bytes()).hexdigest()==sha and rel not in expected,rel
        fixtures.add(rel)
files={p.relative_to(root).as_posix() for p in root.rglob('*') if (p.is_symlink() or p.is_file()) and '.git' not in p.relative_to(root).parts}
assert files==expected|fixtures,(sorted(files-expected-fixtures),sorted(expected-files))
print('revision='+rev,'tracked_blobs_and_modes='+str(len(expected)),'extra_fixture_files='+str(len(fixtures)),'other_files=0')
