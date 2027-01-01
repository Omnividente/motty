# #4783: ordinary file publication on the candidate
**Candidate source test; not an installed-release or protocol failure reproduction.**

I tested the ordinary single-file path on [PixelAlgorithm’s proposed change](https://github.com/t8y2/motty/pull/4783), commit `291a7263dba2f6a8f7a133f9b3473fc745351da1`. I used the Go 1.26.12 Linux/amd64 toolchain and the Viva revision declared by Motty v0.5.24. No production source was changed. The PR was open when checked; these results neither certify a release nor indicate upstream approval.

The test queues a normal download via the production worker and FTP backend, backed by Motty’s existing in-memory test account and a disposable local directory. Its read hook forwards the unmodified source bytes and observes the local destination when the underlying source closes successfully. No network sockets, credentials, actual FTP server or user files are used.

| Operation | Observation |
|---|---|
| New 11-byte file | The name was still unused at source close. Afterwards the final file had all 11 bytes. |
| Replace an existing file with 123,500 bytes | The full prior contents were visible at source close. Afterwards all new bytes were present and the original 0600 permissions were retained. |
| Replace with a legitimately empty file | The prior contents were still present at source close. Afterwards the file was legitimately empty with permissions unchanged. |
| Destination already exists, replacement not allowed | Destination conflict, original bytes retained, no source-close callback. |
| Selected destination changed locally before transfer | Destination conflict, edited bytes retained, no source-close callback. |

Every case ended with exactly one entry in the local directory. Four neighboring stock controls passed: destination conflict retained on resume, skip after disappearance, refusal to replace a directory, and reopening an in-memory FTP read at an offset. Those stock tests have their own distinct scope and do not simulate an installed or live service.

On this candidate the ordinary FTP worker checks the source close result before syncing/closing the local staged file and calling its destination commit. The tests observe **publication order and complete-file behavior**, not a kernel crash/durability guarantee. They do not prove every cancellation or error route. If a listing is stale because a file was genuinely edited down between listing and reading, its old size alone cannot identify a broken transfer. The legitimate empty case above supplied the correct size; it is not a stale-list test. Archive, editor, drag-out, AI, streams to an arbitrary sink, SFTP protocol and GUI behavior are outside this run.

For provenance only: the scoped worker blob is identical at v0.5.24 and the PR base, and differs on the candidate (see `sources.tsv`). **The older version was not executed, and the reported data-loss scenario was not independently reproduced.** The product change belongs to the upstream PR; this packet contains no product patch.

To repeat, use a pristine checkout of the exact PR head with the specified Viva checkout next to it, Go 1.26.12, Python 3 and a populated Go module cache. Run `sh replay.sh /path/to/motty`. It uses a test-only overlay and disables module downloads. `excerpts.txt` contains selected unmodified lines from the focused test, not the full log.
