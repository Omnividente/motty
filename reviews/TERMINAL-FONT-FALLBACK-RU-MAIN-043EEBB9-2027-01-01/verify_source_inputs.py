#!/usr/bin/env python3
"""Read-only verify source tree blob bytes against the exact GitHub revisions.
Pass the two unpacked source roots before running the public test scripts.
Requires public read access to GitHub. No token, push or runtime service.
"""
import hashlib, json, os, sys
from pathlib import Path
from urllib.request import urlopen
specs = [
    ('t8y2/motty', '043eebb9a7f280be66a8201835a46d7c9e7d552b', 'internal/workbench/qa_mixed_font_test.go'),
    ('vivaui/viva','6a61d4d49743e54c1fdb3661f8f0f4f40a85cdf7','internal/platform/linux/qa_mixed_font_test.go'),
]
for (repo, rev, test), root in zip(specs, map(Path, sys.argv[1:]), strict=True):
    with urlopen(f'https://api.github.com/repos/{repo}/git/trees/{rev}?recursive=1', timeout=30) as resp:
        api = json.load(resp)
    assert not api['truncated']
    expected = {b['path']: b['sha'] for b in api['tree'] if b['type'] == 'blob'}
    for rel, oid in expected.items():
        p = root / rel
        data = os.readlink(p).encode() if p.is_symlink() else p.read_bytes()
        assert hashlib.sha1(b'blob '+str(len(data)).encode()+b'\0'+data).hexdigest() == oid, rel
    actual = {p.relative_to(root).as_posix() for p in root.rglob('*') if (p.is_file() or p.is_symlink()) and '.git' not in p.relative_to(root).parts}
    extra = actual - expected.keys()
    assert extra <= {test}, extra
    print(f'QA source {repo} {rev}: {len(expected)} original blobs match; unknown extras=0; test overlay={len(extra)}.')
