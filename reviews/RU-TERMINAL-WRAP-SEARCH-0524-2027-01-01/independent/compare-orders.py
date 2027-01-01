"""Compare CHECK/INDEX lines from two verbose Go test runs; accept no silent drift."""
import json,re,sys
from pathlib import Path
from collections import Counter

def read(path):
 rows={}; index={}
 for s in Path(path).read_text().splitlines():
  if 'CHECK {' in s:
   o=json.loads(s.split('CHECK ',1)[1]); rows.setdefault(o['Lang'],[]).append(o)
  m=re.search(r'INDEX (\S+) normalized=([0-9a-f]{64}) wrapRows=1$',s)
  if m: index[m[1]]=m[2]
 assert set(rows)==set(index)=={'ru','en','zh-CN','zh-TW'}
 assert all(len(rr)==15 for rr in rows.values())
 return rows,index

def main():
 a,index=read(sys.argv[1]);b,after=read(sys.argv[2]); assert index==after
 c=Counter()
 for l in a:
  for i,(old,new) in enumerate(zip(a[l],b[l],strict=True)):
   assert (old['Query'],old['OtherOrder'])==(new['Query'],new['OtherOrder']), (l,i)
   c['non-target ordered vectors unchanged']+=1
   assert old['Count']-(old['Wrap']>=0)==new['Count']-(new['Wrap']>=0)
   if l!='ru' or i not in (2,3,4,11,12): assert old==new,(l,i,old,new)
   if l!='ru': c['non-Russian observations unchanged']+=1
   elif i in (2,3,4):
    assert (old['Wrap'],new['Wrap'],new['Count'])==(-1,0,1)
    c['new RU task queries first and unique']+=1
   elif i in (11,12):
    assert old['Wrap']==-1 and new['Wrap']>=0
    c['shorter RU substring queries also add this row']+=1
   else: c['other Russian observations unchanged']+=1
 print('Unchanged normalized catalogues:',len(index))
 for k,v in sorted(c.items()): print(f'{k}: {v}')
 for i in [0,1,2,3,4,11,12]:
  old,new=a['ru'][i],b['ru'][i]
  print(f"{old['Query']!r}: count {old['Count']} -> {new['Count']}, Display wrap rank {old['Wrap']+1} -> {new['Wrap']+1} (0 = absent)")
if __name__=='__main__': main()
