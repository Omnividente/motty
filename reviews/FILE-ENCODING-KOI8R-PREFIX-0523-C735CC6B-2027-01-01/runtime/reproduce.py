"""Python 3.12+, Go 1.26.12. Usage: python reproduce.py MOTTY_GIT VIVA_GIT
Each repository should contain both named commits. Only temporary trees are
modified. Go dependencies/toolchain must be cached when GOPROXY=off.
"""
from pathlib import Path
import os, shutil, subprocess as sp, sys, tarfile, tempfile
if len(sys.argv)!=3: raise SystemExit(__doc__)
here=Path(__file__).resolve().parent
repos=[Path(s).resolve() for s in sys.argv[1:]]
pairs=[
 ('stable','b49e1b1db90bb573614ca6dccaee7870c675b7a5','17f0f53ab392ad91c7a7043bb2585eea51f290d0'),
 ('main','c735cc6b835e44935d26e2a08cdffa44d39889ac','6a61d4d49743e54c1fdb3661f8f0f4f40a85cdf7')]
with tempfile.TemporaryDirectory() as tmp:
    tmp=Path(tmp); inputs=tmp/'inputs'
    sp.run([sys.executable,here/'make_inputs.py',inputs],check=True)
    env=dict(os.environ,MOTTY_QA_INPUTS=str(inputs),GOWORK='off',GOTOOLCHAIN='local')
    go=env.get('GO','go')
    assert 'go1.26.12' in sp.check_output([go,'version'],env=env,text=True)
    for version,msha,vsha in pairs:
        for path,sha,repo in zip(('motty','viva'),(msha,vsha),repos):
            dest=tmp/version/path; dest.mkdir(parents=True)
            assert sp.check_output(['git','-C',repo,'rev-parse',sha+'^{commit}'],text=True).strip()==sha
            archive=tmp/(version+'-'+path+'.tar')
            sp.run(['git','-C',repo,'archive','--format=tar','--output='+str(archive),sha],check=True)
            with tarfile.open(archive) as tf: tf.extractall(dest,filter='data')
        d=tmp/version/'motty'
        shutil.copyfile(here/'qa_prefix_test.go',d/'internal/filecontent/qa_prefix_test.go')
        log=tmp/(version+'.log')
        cmd=[go,'test','-p=1','-count=1','-v','./internal/filecontent']
        proc=sp.run(cmd,cwd=d,env=env,capture_output=True)
        log.write_bytes(proc.stdout+proc.stderr); print(log.read_text());proc.check_returncode()
        sp.run([sys.executable,here/'check_matrix.py',version,log],check=True)
        if version=='main':
            shutil.copyfile(here/'qa_prefix_editor_test.go',d/'internal/workbench/qa_prefix_editor_test.go')
            pattern='^Test(QACyrillicEditorRecovery|FileEncodingForHost|DecodeFileEventUsesHostEncoding|DocumentReopensOriginalBytesWithSelectedEncoding|DocumentEncodingPromptAfterReload)$'
            sp.run([go,'test','-p=1','-count=1','-v','./internal/workbench','-run',pattern],cwd=d,env=env,check=True)
