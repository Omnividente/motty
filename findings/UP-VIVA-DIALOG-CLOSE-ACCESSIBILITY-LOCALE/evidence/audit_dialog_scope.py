"""Read exact tracked Go sources, count DialogSpec declarations, not UI instances."""
import collections
import re
import subprocess
import sys

repo, *revs = sys.argv[1:]

def git(*args):
    return subprocess.check_output(['git', '-C', repo, *args], text=True)

for index, rev in enumerate(revs):
    if index:
        print()
    paths = [line.split(':', 1)[1] for line in git('grep', '-l', 'ui.DialogSpec{', rev, '--', '*.go').splitlines()
             if not line.endswith('_test.go')]
    groups = collections.defaultdict(list)
    for path in paths:
        source = git('show', rev + ':' + path)
        for match in re.finditer(r'\bui\.DialogSpec\s*\{', source):
            end, depth = match.end(), 1
            while depth:
                if source[end] in ('"', "'", '`'):
                    quote = source[end]
                    end += 1
                    while source[end] != quote:
                        if quote != '`' and source[end] == '\\':
                            end += 1
                        end += 1
                elif source.startswith('//', end):
                    end = source.index('\n', end)
                elif source.startswith('/*', end):
                    end = source.index('*/', end) + 1
                elif source[end] == '{':
                    depth += 1
                elif source[end] == '}':
                    depth -= 1
                end += 1
            spec = source[match.end():end - 1]
            close = re.search(r'\bCloseID\s*:\s*([^,\n}]+)', spec)
            no_close = re.search(r'\bNoClose\s*:\s*([^,\n}]+)', spec)
            close_id = close.group(1).strip() if close else '<none>'
            hidden = no_close.group(1).strip() if no_close else ''
            if hidden == 'true':
                flag = 'NoClose true'
            elif close_id in ('<none>', '0', 'gfx.ID{}'):
                flag = 'missing/zero CloseID'
            elif hidden and hidden != 'false':
                flag = 'dynamic NoClose'
            else:
                flag = 'close-capable'
            row = f'{path}:{source.count(chr(10), 0, match.start()) + 1} {close_id}'
            if hidden:
                row += f' (NoClose={hidden})'
            groups[flag].append(row)
    print(f'REV {rev} files {len(paths)} total {sum(map(len, groups.values()))}')
    for flag in ('close-capable', 'NoClose true', 'dynamic NoClose', 'missing/zero CloseID'):
        rows = groups[flag]
        print(f'{flag}: {len(rows)}')
        if rows:
            print('\n'.join(rows))
