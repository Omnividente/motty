"""Check 11 printed observations, separately checking Unicode, charset and bytes.
Usage: python check_matrix.py stable|main <actual-go-test-output.log>
"""
import pathlib,re,sys
rev, filename=sys.argv[1:]
assert rev in ('stable','main')
safe = 'chooser' if rev=='main' else 'latin'
want={'ascii':'utf','utf8-long':'utf','koi-short':'chooser','koi-paragraph':'chooser',
      'koi-long':safe,'koi-before-boundary':'latin','koi-at-boundary':safe,
      'koi-long-host-koi':'koi','koi-before-host-koi':'koi','koi-long-host-utf8':safe,
      'koi-long-host-latin1':'latin'}
modes={'utf':('decoded','UTF-8','true','true','true','true'),
       'koi':('decoded','KOI8-R','true','true','true','true'),
       'latin':('decoded','ISO-8859-1','false','false','true','true'),
       'chooser':('chooser','-','NA','NA','NA','NA')}
seen=set()
for line in pathlib.Path(filename).read_text().splitlines():
    row=re.search(r'case=(\S+).* result=(\S+) selected=(\S+) unicode=(\S+) expectedEncoding=(\S+) noOpBytes=(\S+) breaks=(\w+)',line)
    if row:
        name,*values=row.groups()
        assert name not in seen and tuple(values)==modes[want[name]], (name,values)
        seen.add(name)
assert seen==set(want) and len(seen)==11, seen
print(f'{rev}: 11/11 expected outcome rows (chooser != correct text; byte identity != correct text)')
