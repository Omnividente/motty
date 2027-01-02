#!/usr/bin/env python3
"""Read private go test stdout and exits, then emit case counts and selected original observation lines."""
import collections,re,sys
from pathlib import Path
w=Path(sys.argv[1]); dest=Path(sys.argv[2])
suites=['search','font','tab','relay','inactive','excel','container','scroll']
marker={
 'search':['stage=stop','stage=return-s3','enter language=','reader 1 painted=','reader 0 painted='],
 'font':['ENTER locale=','CONTROL mode=','SUBMIT mode='],
 'tab':['REVIEW siblings_two_cold:','REVIEW siblings_two_ready:'],
 'relay':['reachability initial-full-warning=','keyboard-cancel=true','full warning not reachable'],
 'inactive':['stage=switch','two actual Cancel clicks;'],
 'excel':['stage=switch','two actual Cancels;'],
 'container':['stage=switch','guards=PASS'],
 'scroll':[]}
rows=[];ex=[]
for v in ['stock','staged']:
 for group in suites:
  lines=(w/f'{v}-{group}.log').read_text().splitlines();rc=int((w/f'{v}-{group}.exit').read_text()); assert not any('no tests to run' in z or 'panic:' in z for z in lines)
  runs=[z.split()[-1] for z in lines if z.startswith('=== RUN')]
  outs={m[2]:m[1] for z in lines if (m:=re.search(r'^\s*--- (PASS|FAIL|SKIP): (\S+) \(',z))}
  assert len(runs)==len(set(runs)) and set(runs)==set(outs) and runs
  leaves=[z for z in runs if not any(k.startswith(z+'/') for k in outs)]
  assert all(outs[z]!='SKIP' for z in leaves)
  fail=[z for z in leaves if outs[z]=='FAIL']; assert rc==int(bool(fail)) and lines[-1]==('FAIL' if rc else 'PASS')
  rows.append('\t'.join(map(str,[v,group,len(leaves),len(leaves)-len(fail),len(fail),rc,','.join(fail) or '-'])))
  seen=collections.defaultdict(int); selected=[]
  for z in lines:
   for pat in marker[group]:
    if pat not in z:continue
    budget=4 if group in ['font','tab','search'] else 2
    if seen[pat]<budget: selected.append(z)
    seen[pat]+=1; break
  if selected:ex.append(f'## {v} / {group}\n'+'\n'.join(selected))
(dest/'results.tsv').write_text('variant\tgroup\tleaf-count\tpassed\tfailed\texit\tfailed-leaves\n'+'\n'.join(rows)+'\n')
(dest/'observations.txt').write_text('Selected original lines in per-group run order. Temporary test settings and file/directory names are synthetic. Counts in results.tsv come from full exit records and named test results.\n\n'+'\n\n'.join(ex)+'\n')
