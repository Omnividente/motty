# Directory completion with a cold Cyrillic path (#4752)

**Scope:** source regression evidence for [Motty #4752](https://github.com/t8y2/motty/issues/4752#issuecomment-8274712849), not a new product patch. The maintainer announced the existing fix for v0.5.24. At test time v0.5.23 was the latest *published* release. This is not a packaged v0.5.24 retest.

## What was exercised

The two regression tests added by [8871fcb9](https://github.com/t8y2/motty/commit/8871fcb9b072644b60b0a53a52e7c682f3674572) preload an ASCII directory tree; one also defers shell echo. Here, echo stays immediate and the directory result is deliberately delayed. A disposable fake connection supplies terminal input/output. Tab/text events use the workbench input path; its real names-only worker calls a gated in-memory `ReadDir`, then delivers the result to the ordinary wake loop. Each directory starts uncached; its request, in-flight unfetched state, release, actual shell edit and ordered read list are checked. No candidate list or completion result is fabricated in the controller.

Exact paired sources and archive/tree verification are in [provenance.json](provenance.json). Main uses its CI Viva pin; v0.5.23 uses its *release* Viva pin (not the older pin in tagged CI). All four files touched by the fix are byte-identical between 8871fcb9 and the tested main. These are source pairs, not a one-variable dependency experiment.

## Main result

The initial root was read, then the first Tab changed `cd Пр` to `cd Проекты/`. The child listing was still blocked after that edit had echoed:

| Forward Tabs during the blocked read | After releasing the listings |
| --- | --- |
| 0 | Parent remained unchanged; no unsolicited descent. |
| 1 | `cd Проекты/Черновики\ 2027/`; delivery of the next listing did not type another level. |
| 2 | First result typed `Черновики\ 2027/`; the second typed `Итоги/`. The final empty listing caused no extra edit. |

The backslash before the space is a single byte in the typed command. Directory reads use the actual unescaped name. No raw Tab, carriage return or newline reached the synthetic shell in these enabled cases. With two siblings, **one queued** Tab chose Март, a subsequent manual Tab chose Январь, and another manual Tab wrapped to Март without reading either sibling. With cycling off and the list already open, one literal Tab was forwarded and no command was submitted. These sibling counts do not establish parity for *two* queued presses at a branch.

## Stable comparison and status

In v0.5.23 the first Tab completed the parent, but the menu kept its old row. The same forward oracle failed in all four enabled cases at the first missing child read; the disabled control and a stock shell-suggestion pass-through test passed. A separate v0.5.23-only witness sent four Tabs: the prompt remained `cd Проекты/` on all four, the only backend read was `/qa`, and the shell received neither a literal Tab nor a submit. The unchanged historical source therefore does not reach the later branch-timing scenario.

The main run exited 0 (five subcases); the stable forward run exited 1 as expected, while its separate historical witness passed. [Main excerpt](candidate-excerpt.txt) · [Stable excerpt](stable-excerpt.txt). The shell in these reproductions is simulated. The main-only sibling timing differential, if investigated, is a separate question.

## Reproduce

Run `bash reproduce.sh MOTTY_SOURCE VIVA_SOURCE` with clean source copies at either exact pair in provenance.json and a compatible Go toolchain (tested with Go 1.26.12 on Linux). The script copies the trees into a scratch directory, adds only test files and leaves the originals untouched. If working offline, prepopulate the Go module cache and set `GOPROXY=off`. See the ordered, abridged original output. Nothing here opens a real SSH connection, starts a physical terminal emulator or Linux Bash/Readline process, or proves behavior of an installed package or network server.
