#!/usr/bin/env python3
"""Run only the selected ordinary reads. Sources are test-only overlays."""
import argparse
import json
import os
import pathlib
import subprocess
import tempfile

p = argparse.ArgumentParser()
p.add_argument('motty', type=pathlib.Path)
p.add_argument('--go', default='go')
p.add_argument('--package', choices=('all','sftpclient','workbench'), default='all')
a = p.parse_args()
root = a.motty.resolve()
here = pathlib.Path(__file__).resolve().parent
for repo, want in ((root, 'a90c38d5a34cf779702e2572f854982d1f9180ec'),
                   (root.parent/'viva', '6db0e0fe750d7e4006015565744eee84a626dc0b')):
    got = subprocess.check_output(['git', '-C', str(repo), 'rev-parse', 'HEAD'], text=True).strip()
    if got != want:
        raise SystemExit('wrong Motty or Viva commit')
    subprocess.run(['git', '-C', str(repo), 'diff', '--quiet', 'HEAD', '--'], check=True)
sets = [('sftpclient', 'zz_review_healthy_document_test.go', 'TestReviewHealthyDocumentReads|TestFTPBackendListsAndReads'),
        ('workbench', 'zz_review_healthy_promise_test.go', 'TestReviewHealthyPromisedFile|TestRemotePromisesDecodeLegacyEncodedNames')]
env = dict(os.environ, GOPROXY='off', GOSUMDB='off', GOWORK='off', GOTOOLCHAIN='local', GOTELEMETRY='off')
if 'go1.26.12 ' not in subprocess.check_output([a.go, 'version'], env=env, text=True):
    raise SystemExit('Go 1.26.12 required')
with tempfile.TemporaryDirectory() as tmp:
    for pkg, filename, selected in sets:
        if a.package not in ('all', pkg):
            continue
        target = root/'internal'/pkg/filename
        src = here/filename
        if target.exists() and target.read_bytes() != src.read_bytes():
            raise SystemExit('conflicting test filename; use clean checkout')
        overlay = pathlib.Path(tmp)/'overlay.json'
        overlay.write_text(json.dumps({'Replace': {str(target): str(src)}}))
        subprocess.run([a.go, 'test', '-overlay='+str(overlay), '-mod=readonly', '-p=1', '-vet=off',
                        '-count=1', '-v', '-run', '^('+selected+')$', '-timeout=5m', './internal/'+pkg], cwd=root, env=env, check=True)
