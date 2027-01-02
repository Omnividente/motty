#!/usr/bin/env python3
"""Concatenate selected unedited log lines in suite/run order. Section labels are not program output."""
import re,sys
from pathlib import Path
w,d=map(Path,sys.argv[1:3])
markers={
'container':['stage=switch','guards=PASS'],
'excel':['stage=switch','two actual Cancels'],
'sync':['stage=switch','two actual Cancels'],
'relay':['summary visible-lines=','guard cancelled='],
'retention':['unchanged query '],
'tab':['cold=','stage=cancelled','stage=reverse-'],
'font-rows':['FRAME stage=switch','FRAME stage=switched','GUARD kind='],
'font-enter':['FOCUS stage=after','ENTER locale='],
'alias':['ROW locale=','GUARD locale='],
'interaction':['WebDAV result count','stage=','guard locale=']}
for side in ('baseline','candidate'):
    out=[]
    for group,phrases in markers.items():
        name=side+'-'+group+'.log'
        lines=(w/name).read_text().splitlines()
        selected=[x for x in lines if re.search(r'\.go:\d+: ',x) and any(t in x for t in phrases)]
        assert selected,(side,group)
        out+=['# '+name]+selected+[lines[-1],'']
    (d/(side+'-excerpts.txt')).write_text('\n'.join(out)+'\n')
