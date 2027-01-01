# Timing changes the selected sibling after a completed directory

**Separate from the successful single-child chain retest of [#4752](https://github.com/t8y2/motty/issues/4752#issuecomment-8274712849).** Tested on pre-release Motty main `043eebb9a7f280be66a8201835a46d7c9e7d552b` with its exact CI Viva `6a61d4d49743e54c1fdb3661f8f0f4f40a85cdf7`. This is not a report about an installed v0.5.23 or v0.5.24. At test time v0.5.23 did not reach this branch at all: it kept its previous single row.

## Two identical key events, two different rows

Complete the only matching parent, `Проекты/`. Its contents are two directories, `Март/` and `Январь/`. Send two forward Tab key events. If the names are already loaded, the input becomes `cd Проекты/Январь/`. If both keys arrive before that same listing resolves, original main leaves `cd Проекты/Март/` and one queued press remains unconsumed after the shell echo and 16 additional wakes.

| Unmodified main | Rows ready | Held until rows arrive |
| --- | --- | --- |
| 1 Tab | Март, pending 0 | Март, pending 0 |
| 2 Tabs | Январь, pending 0 | Март, **pending 1** |
| 3 Tabs | Март, pending 0 | Март by coincidence, **pending 2** |

The workbench received the same key counts and actual folder names; the changed variable was delivery time. No raw Tab or Enter was sent to the shell. Escape before the result and normal backward cycling remained correct. [Ordered baseline excerpt](baseline-excerpt.txt).

## Local candidate for review

[Patch](cold-directory-siblings.patch): only the wake-loop call identifies itself as draining previously held input. After the ordinary first-row choice, if every row is a plain validated slash-ending path and the list has at least two such rows, the remaining forward presses select the final sibling modulo the number of rows. The normal owner, line and insertion checks still perform the actual edit. There is no new shell-edit routine, synthetic key injection, busy loop or extra directory read. With a single directory, the remaining presses still wait for each descendant's own lookup. Mixed or unselectable lists are intentionally not generalized.

This coalesces the final choice for a burst of queued sibling keys; it does not promise to render or transmit every intermediate highlight. No application source changes in a shared branch, no upstream PR, and no integration or release claim.

## Actual candidate result

The matched in-memory timing run changed from **6/8 on original main (exit 1)** to **8/8 on the local candidate (exit 0)**. Cold 2 now ends on Январь (index 1); cold 3 wraps to Март (index 0), both with no count left. The candidate run also passed five original cold/sibling/off subcases, three cancellation/changed-prefix/empty-result guards, six three-sibling timing and wrap cases (1, 5 or 7 Tabs), nine helper-scope controls and all three named stock tests (including the upstream warm-cache/delayed-echo tests). That is eight top-level tests and 31 nested subcases, not 39 independent user workflows. The additional scope/guard cases are candidate checks, not missing historical measurements backfilled into the original run.

[Ordered candidate excerpt](candidate-excerpt.txt) · [Source and diff identity](provenance.json). The primary run used the two replacement files as a Go build overlay; their exact Git blobs match the included diff. The original source files were not edited. A physical client, packet timing on a live server and Russian translation strings are outside this result.

## Reproduce

Use the exact clean main Motty and matching CI Viva source copies above, Linux and Go 1.26.12:

```sh
bash reproduce.sh /path/to/motty /path/to/viva baseline
bash reproduce.sh /path/to/motty /path/to/viva candidate
```

The wrapper edits only new temporary copies. For an offline run prepopulate the Go module cache and set `GOPROXY=off`. The in-memory remote blocks its actual `ReadDir` until the test releases it; the ordinary asynchronous names-only worker and wake loop deliver the result. Shell echo is immediate in this timing comparison. The observations concern source behavior in a synthetic session. No live SSH/SFTP server, real Bash/Readline process, packaged client or physical keyboard has been exercised here.
