"""Offline v0.5.25 checks. Inputs described in README; does not execute an archive member."""
import hashlib
import json
import re
import struct
import subprocess
import sys
import tarfile
import zipfile
from pathlib import Path

REV = 'f9cbeb2668f10871d34e7237a098fb63d26ee16a'
ASSETS = ['SHA256SUMS', 'motty-0.5.25-linux-amd64.tar.gz', 'motty-0.5.25-windows-amd64.zip',
          'motty_0.5.25_amd64.deb', 'motty-0.5.25-1.x86_64.rpm', 'motty-0.5.25-windows-amd64-win7.zip', 'SIGNATURES', 'motty-0.5.25-linux-amd64.PKGBUILD']

def rpm_header(data, pos):
    assert data[pos:pos+4] == b'\x8e\xad\xe8\x01'
    count, size = struct.unpack_from('>2I', data, pos+8)
    pos += 16
    start = pos + 16 * count
    values = data[start:start+size]
    result = {}
    for i in range(count):
        tag, kind, offset, n = struct.unpack_from('>4I', data, pos+16*i)
        if kind in (6, 8, 9):
            result[tag] = [v.decode() for v in values[offset:].split(b'\0', n)[:n]]
    return result, start + size

def buildinfo(binary, platform):
    magic = b'\xff Go buildinf:'
    pos = binary.index(magic)
    assert pos % 16 == 0 and binary[pos+14:pos+16] == bytes([8,2])
    pos += 32
    def read_string():
        nonlocal pos
        size = shift = 0
        while True:
            c = binary[pos]
            pos += 1
            size |= (c & 127) << shift
            if c < 128:
                break
            shift += 7
        pos += size
        return binary[pos-size:pos]
    ver = read_string().decode()
    lines = read_string()[16:-16].decode().splitlines()
    assert ver == 'go1.26.12'
    assert all(x in lines for x in ['path\tmotty/cmd/motty', 'mod\tmotty\tv0.5.25\t',
        'build\tGOOS='+platform, 'build\tGOARCH=amd64', 'build\tvcs.revision='+REV,
        'build\tvcs.modified=false', 'dep\tgithub.com/vivaui/viva\tv0.0.0', '=>\t../viva\t(devel)\t'])
    print(f'{platform}: {ver}, amd64, motty v0.5.25, revision {REV}, modified=false')

def main():
    if not __debug__:
        raise SystemExit('Run without -O: verification uses assertions.')
    directory = Path(sys.argv[1])
    release = json.loads(Path(sys.argv[2]).read_text())
    assert release['id'] == 507287471 and release['tag_name'] == 'v0.5.25'
    assert release['draft'] is False and release['prerelease'] is False
    assert len({x['name'] for x in release['assets']}) == len(release['assets']) == 23
    assets = {x['name']: x for x in release['assets']}
    sums = {}
    for row in (directory/'SHA256SUMS').read_text().splitlines():
        if not row:
            continue
        digest, name = row.split('  ')
        assert re.fullmatch('[a-f0-9]{64}', digest) and name not in sums
        sums[name] = digest
    assert len(sums) == 22 and sums.keys() == assets.keys()-{'SHA256SUMS'}
    assert all(assets[n]['digest'] == 'sha256:'+h for n,h in sums.items())
    print('Manifest and GitHub asset metadata: 22/22')
    for name in ASSETS:
        asset = directory/name
        digest = hashlib.sha256(asset.read_bytes()).hexdigest()
        assert asset.stat().st_size == assets[name]['size'] and 'sha256:'+digest == assets[name]['digest']
        print(name, asset.stat().st_size, digest, sep='\t')
    with tarfile.open(directory/ASSETS[1]) as archive:
        buildinfo(archive.extractfile('motty-0.5.25-linux-amd64/motty').read(), 'linux')
        desktop = archive.extractfile('motty-0.5.25-linux-amd64/motty.desktop').read().decode()
        mime, = [l for l in desktop.splitlines() if l.startswith('MimeType=')]
        assert mime == 'MimeType=x-scheme-handler/ssh;x-scheme-handler/telnet;x-scheme-handler/sftp;x-scheme-handler/xshell;x-scheme-handler/xftp;x-scheme-handler/jms;'
        print('Linux portable .desktop:', mime)
    with zipfile.ZipFile(directory/ASSETS[2]) as archive:
        buildinfo(archive.read('motty.exe'), 'windows')
        print('Standard Windows archive:', ', '.join(archive.namelist()))
    with zipfile.ZipFile(directory/ASSETS[5]) as archive:
        assert set(archive.namelist()) == {'motty.exe','motty-data/README.txt'}
        print('Win7 archive:', ', '.join(archive.namelist()))
        buildinfo(archive.read('motty.exe'), 'windows')
    fields = subprocess.check_output(['dpkg-deb', '-f', directory/ASSETS[3],
               'Package', 'Version', 'Architecture', 'Depends', 'Recommends'], text=True)
    print(fields.strip())
    assert 'libxcb1' in fields and 'Recommends: libxcb-cursor0, libvulkan1' in fields and 'xcb-xkb' not in fields
    rpm = (directory/ASSETS[4]).read_bytes()
    assert rpm[:4] == b'\xed\xab\xee\xdb'
    _, end = rpm_header(rpm, 96)
    header,_ = rpm_header(rpm,(end+7)&~7)
    for tag in [1000,1001,1002,1022,1049,5046]:
        print(f'RPM {tag}: '+', '.join(header[tag]))
    assert 'libxcb.so.1()(64bit)' in header[1049] and header[5046] == ['libxcb-cursor.so.0()(64bit)', 'libvulkan.so.1()(64bit)']
    assert not any('xcb-xkb' in s for s in header[1049]+header[5046])

if __name__ == '__main__':
    main()
