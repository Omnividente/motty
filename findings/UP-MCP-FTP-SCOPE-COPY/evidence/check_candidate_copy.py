"""One-off audit of the proposed desktop catalog wording, not a shipping test."""
from pathlib import Path
import json,re,subprocess
import sys
if len(sys.argv)!=2: raise SystemExit('usage: python3 check_candidate_copy.py PATH_TO_MOTTY_CHECKOUT')
root=Path(sys.argv[1]).resolve()
words={
 'english':(["edit or delete files","without approval","FTP/FTPS hosts support file operations only","run commands","sudo","persistent shells"],["skips approval","edit or delete files","FTP/FTPS hosts support file operations only","accessible Motty sessions","on authorized SSH hosts","sudo","persistent shells","when HTTP is enabled again"]),
 'russian':(["изменять и удалять файлы","подтверждение не требуется","FTP- и FTPS-хостах доступны только операции с файлами","На SSH-хостах","выполнять команды","sudo","постоянные сеансы оболочки"],["подтверждение не требуется","изменять и удалять файлы","FTP- и FTPS-хостах доступны только операции с файлами","доступных сеансах Motty","на разрешённых SSH-хостах","sudo","постоянные сеансы оболочки","При повторном включении HTTP эти разрешения сохранятся"]),
 'chinese':(["修改或删除","无需审批","FTP/FTPS 主机仅支持文件操作","在 SSH 主机上还可执行命令","sudo","持久 Shell"],["无需审批","修改或删除","FTP/FTPS 主机仅支持文件操作","可访问的 Motty 会话","已授权的 SSH 主机上执行命令","在这些 SSH 主机上使用 sudo","持久 Shell","重新开启 HTTP 服务时，这些权限仍然生效"]),
 'traditional':(["修改或刪除","無需核准","FTP/FTPS 主機僅支援檔案操作","在 SSH 主機上還可執行指令","sudo","持久 Shell"],["無需核准","修改或刪除","FTP/FTPS 主機僅支援檔案操作","可存取的 Motty 工作階段","已授權的 SSH 主機上執行指令","在這些 SSH 主機上使用 sudo","持久 Shell","重新開啟 HTTP 服務時，這些權限仍然生效"]),
}
repo='249b2c9294904a988ce1638ce6f1e008e6833a7b'
def rows(raw):return {k:json.loads(v) for k,v in re.findall(r'(?m)^\s*(\w+):[ \t]*("(?:[^"\\]|\\.)*"),[ \t]*$',raw)}
def git(*a):return subprocess.check_output(['git',*a],cwd=root,text=True)
for locale,(stdio,http) in words.items():
 file=f'internal/i18n/{locale}.go'
 new=(root/file).read_text(); old=git('show',f'{repo}:{file}')
 a,b=rows(old),rows(new)
 keys={'MCPAllowAllWarning','AgentAllowAllWarning'}
 if locale in ('english','russian'): keys.add('MCPEnableDesc')
 assert a.keys()==b.keys()
 assert {k for k in a if a[k]!=b[k]}==keys
 for field,need in [('MCPAllowAllWarning',http),('AgentAllowAllWarning',stdio)]:
  assert all(w in b[field] for w in need),(locale,field,[w for w in need if w not in b[field]])
  print(f'{locale}/{field}: {len(need)} candidate-specific wording anchors; human semantic review also required')
 for field in ('MCPHTTPDescription','AgentsDescription','MCPHostTerminalsDesc','AgentHostsAll','MCPAllowAllBody','AgentAllowAllBody'):
  assert a[field]==b[field]
 if locale in ('english','russian'):assert 'SSH' not in b['MCPEnableDesc'] and 'HTTP' in b['MCPEnableDesc'] and 'stdio' in b['MCPEnableDesc']
 else:assert b['MCPEnableDesc']==a['MCPEnableDesc']
print('Scope: 10 changed scalar catalog values; controls/confirmations above unchanged.')
