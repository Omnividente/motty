#!/usr/bin/env python3
"""Replay the healthy workbench text-adapter checks against exact source, offline."""
import argparse, json, os, pathlib, subprocess, tempfile
p = argparse.ArgumentParser()
p.add_argument('motty', type=pathlib.Path)
p.add_argument('--go', default='go')
a = p.parse_args()
app = a.motty.resolve()
head = "a90c38d5a34cf779702e2572f854982d1f9180ec"
viva = "6db0e0fe750d7e4006015565744eee84a626dc0b"
for repo, want in ((app, head), (app.parent / 'viva', viva)):
    got = subprocess.check_output(['git', '-C', str(repo), 'rev-parse', 'HEAD'], text=True).strip()
    if got != want:
        raise SystemExit('wrong Motty or Viva commit')
    subprocess.run(['git', '-C', str(repo), 'diff', '--quiet', 'HEAD', '--'], check=True)
env = dict(os.environ, GOPROXY='off', GOSUMDB='off', GOWORK='off', GOTOOLCHAIN='local', GOTELEMETRY='off')
if 'go1.26.12 ' not in subprocess.check_output([a.go, 'version'], env=env, text=True):
    raise SystemExit('Go 1.26.12 required')
test = pathlib.Path(__file__).resolve().with_name('healthy_text_adapter_test.go')
target = app/'internal'/'workbench'/test.name
if target.exists() and target.read_bytes() != test.read_bytes():
    raise SystemExit('conflicting test filename; use clean checkout')
with tempfile.TemporaryDirectory() as tmp:
    overlay = pathlib.Path(tmp)/'overlay.json'
    overlay.write_text(json.dumps({'Replace': {str(target): str(test)}}))
    subprocess.run([a.go, 'test', '-overlay='+str(overlay), '-p=1', '-mod=readonly', '-vet=off',
                    '-count=1', '-run', '^TestHealthyRemoteTextAdapter$', '-v', '-timeout=90s',
                    './internal/workbench'], env=env, cwd=app, check=True)
