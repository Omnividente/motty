from pathlib import Path
import os,hashlib,sys
def obj(t,data):
 return hashlib.sha1(t.encode()+b" "+str(len(data)).encode()+b"\x00"+data).digest()
def tree(path):
 a=[]
 for f in path.iterdir():
  n=os.fsencode(f.name)
  if f.is_symlink(): mode,h=b'120000',obj("blob",os.fsencode(os.readlink(f)))
  elif f.is_file(): mode,h=(b'100755' if f.stat().st_mode&0o111 else b'100644'),obj("blob",f.read_bytes())
  elif f.is_dir(): mode,h=b'40000',tree(f)
  else:raise ValueError(f)
  a.append((n+(b'/' if mode==b'40000' else b''),mode+b' '+n+b'\x00'+h))
 return obj("tree",b''.join(v for _,v in sorted(a)))
for p,ref in zip(sys.argv[1::2],sys.argv[2::2]):
 h=tree(Path(p)).hex();print(p,h,ref,flush=True)
 if h!=ref:sys.exit(1)
