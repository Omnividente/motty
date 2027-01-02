#!/usr/bin/env python3
"""Compare patch orders in two temporary Git indexes. No new or combined patch is emitted."""
import os,subprocess as sp,sys,tempfile
from pathlib import Path
w=Path(sys.argv[1]).resolve(); ref='f9cbeb2668f10871d34e7237a098fb63d26ee16a'
paths=[x.split('  ',1)[1] for x in Path(__file__).with_name('patches.sha256').read_text().splitlines()]
assert len(paths)==len(set(paths))==8
with tempfile.TemporaryDirectory() as t:
 results=[]
 for index,order in enumerate([paths,list(reversed(paths))]):
  env={**os.environ,'GIT_INDEX_FILE':f'{t}/idx{index}'}
  def git(*args):return sp.check_output(['git','-C',str(w/'motty'),*args],text=True,env=env)
  git('read-tree',ref)
  for path in order:
   git('apply','--cached','--check','--whitespace=error-all',str(w/'inputs'/path)); git('apply','--cached','--whitespace=error-all',str(w/'inputs'/path))
  git('diff','--cached','--check',ref)
  names=git('diff','--cached','--name-only',ref).splitlines()
  assert len(names)==10 and all(n.startswith('internal/workbench/') for n in names)
  tree=git('write-tree').strip(); blob=git('rev-parse',':internal/workbench/settings_search.go').strip()
  assert blob=='aff114920961611fa750a9df1a8bbfc8045c49d5'
  results.append(tree);print('order='+('reviewer' if index==0 else 'main-run'),'patches=8 paths=10','tree='+tree,'search='+blob)
 assert results[0]==results[1]
