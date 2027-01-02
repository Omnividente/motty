#!/usr/bin/env python3
"""Check exact leaves/expected baseline failures; preserve observed status for every dispatched leaf."""
import csv, re, sys
from pathlib import Path
w=Path(sys.argv[1]); dest=Path(sys.argv[2]) if len(sys.argv)>2 else None
# Each group runs its test once: the entries below name all the *expected* negatively affected base leaves.
plans={
'container':(2,[r'(modal|detached)/running/en-to-ru/820x580-px18']),
'excel':(2,[r'(export|preview)/820x580-px18/en-to-ru']),
'sync':(1,[r'820x580-px18/en-to-ru']),
'relay':(2,[r'ru/820x580-px18']),
'retention':(2,[r'en|ru']),
'tab':(8,[r'cold_true_tabs_[23]']),
'font-rows':(4,[r'(en-ru|ru-en)/820/(terminal|interface)/leaves']),
'font-enter':(2,[]),
'alias':(8,[r'ru/820x580/(ru-scroll|ru-wheel-chord)']),
'interaction':(2,[r'ru/0'])}
rows=[]; suite_stats=[]
for variant in ('baseline','candidate'):
    assert (w/f'{variant}-build.exit').read_text().strip()=='0'
    for k,(n,pats) in plans.items():
        lines=(w/f'{variant}-{k}.log').read_text().splitlines()
        assert not any('no tests to run' in x or 'panic:' in x for x in lines)
        runs=[s.split()[-1] for s in lines if s.startswith('=== RUN')]
        statuses={m[2]:m[1] for s in lines if (m:=re.search(r'^\s*--- (PASS|FAIL|SKIP): (\S+) \(',s))}
        assert len(runs)==len(set(runs)) and set(statuses)==set(runs),(k,runs,statuses)
        leaves=[x for x in runs if not any(y.startswith(x+'/') for y in runs)]
        assert len(leaves)==n,(k,len(leaves),n)
        fails=[]
        for full in leaves:
            _,_,case=full.partition('/')
            expect='FAIL' if variant=='baseline' and any(re.fullmatch(p,case) for p in pats) else 'PASS'
            assert statuses[full]==expect,(variant,k,case,expect,statuses[full])
            rows.append([variant,k,full,statuses[full]])
            if expect=='FAIL': fails.append(full)
        rc=int((w/f'{variant}-{k}.exit').read_text())
        assert rc==int(bool(fails)),(variant,k,rc,fails)
        assert lines[-1]==('FAIL' if fails else 'PASS'),(variant,k,lines[-1])
        suite_stats.append([variant,k,len(leaves),n-len(fails),len(fails),rc])
if dest:
    for name,head,data in [('outcomes.tsv',('side','group','leaf','status'),rows),('suites.tsv',('side','group','leaves','passed','failed','exit'),suite_stats)]:
        with (dest/name).open('w',newline='') as f:
            writer=csv.writer(f,delimiter='\t',lineterminator='\n'); writer.writerow(head); writer.writerows(data)
for v in ('baseline','candidate'):
    ss=[x for x in suite_stats if x[0]==v]
    print(v, 'suites',len(ss), 'leaf_cases',sum(x[2] for x in ss),'pass',sum(x[3] for x in ss),'fail',sum(x[4] for x in ss))
