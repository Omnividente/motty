"""Read-only comparison of selected function text and catalog entries (not binary verification).
Usage: python3 verify_release_core.py HEAD_REPO RELEASE_REPO
"""
import re
import subprocess
import sys

head_repo, release_repo = sys.argv[1:3]
head = "b36f1a8bec4eacc401688b57ebdfdb55734ad48e"
release = "e99aa746ca6e576271f5e06d5bcd3fd46bd1d5e8"

def blob(ref, path):
    return subprocess.check_output(
        ["git", "-C", head_repo if ref == head else release_repo, "show", ref + ":" + path]
    ).decode("utf-8")

keys = (
    "SyncRunFailedFmt SyncFailedFmt BackupFailedFmt BackupPartialRestoreFmt "
    "BackupSecretsFailedFmt SyncErrFields S3ErrFields GistErrFields "
    "RepofileErrFields SyncErrNeedsVault SyncErrNoStore BackupErrSessions "
    "SyncErrVersionsUnavailable BackupErrTooNew VaultKeyLost"
).split()
for name in ["english", "russian", "chinese", "traditional"]:
    path = f"internal/i18n/{name}.go"
    pattern = re.compile(r"^\s*(\w+):\s*(.*)$", re.M)
    a = dict(pattern.findall(blob(head, path)))
    b = dict(pattern.findall(blob(release, path)))
    diff = [k for k in keys if a[k] != b[k]]
    print(name, len(keys) - len(diff), len(keys), diff)
    assert not diff
for path, funcs in [
    ("internal/workbench/backup_ui.go", [
        "syncTexts", "backupErrorText", "syncLogin",
        "applyBackupScopeRestamp", "runSyncRestore", "finishSyncRestore", "syncFailed",
    ]),
    ("internal/workbench/sync_engine.go", ["mergeRemote"]),
]:
    a, b = blob(head, path), blob(release, path)
    for f in funcs:
        pattern = re.compile(
            r"^func \(state \*State\) " + f + r"\(.*?(?=^func |\Z)", re.M | re.S
        )
        same = pattern.search(a).group(0) == pattern.search(b).group(0)
        print(f, same)
        assert same
