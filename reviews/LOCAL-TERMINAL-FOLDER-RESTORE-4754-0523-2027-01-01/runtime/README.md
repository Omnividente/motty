# #4754 — what “Last folder” restores in a built-in local terminal

**Triage, not a confirmed macOS defect or an issue resolution.** The reporter identifies Motty v0.5.23 and macOS 15.8.4 and reports returning to `~` on a normal reopen, also asking to resume an AI CLI. The report does not establish a built-in local terminal, the shell, or its folder setting. The earlier maintainer test concerned a saved host on Linux/Bash. See the [maintainer's questions](https://github.com/t8y2/motty/issues/4754#issuecomment-8274709637) and the [reporter's clarification](https://github.com/t8y2/motty/issues/4754#issuecomment-8278784494).

**Source:** [Motty v0.5.23](https://github.com/t8y2/motty/releases/tag/v0.5.23), with Viva from the release body. Inputs, trees and archive hashes are recorded in `source-provenance.json`. No application patch.

## Results from the tagged source

On Linux amd64 with Go 1.26.12 and real Bash 5.2.37 pseudoterminals in an isolated workbench test, **9/9 lifecycle cases passed**. Each row ran with all three network reconnect policies (off, current tab and all tabs):

| Built-in local tab on reopen | Actual Bash `pwd -P` after reopening | Passed |
| --- | --- | --- |
| Default Home; old directory still exists | Disposable home | 3/3 |
| Last folder; old directory still exists | Its own saved directory, including a space | 3/3 |
| Last folder; saved directory renamed after exit | Disposable home | 3/3 |

Each first Bash changed directory. Its ordinary integrated prompt updated both the per-tab and last-known paths. The test read the saved state after `State.Close()`, constructed a fresh workbench state from disk, and used production `PrepareInitialLocalSessions()` and `Wake()`. Both shell instances emitted their own `pwd -P` and PID; all nine second shells had a different PID and lacked a marker exported only in the first shell. Zero requests reached the fake network dialer. This exercised **real Bash processes**, not a whole-app process restart, macOS app quit, native GUI, installed binary, remote host, AI CLI or multiplexer session.

Headless settings search and click test: **3/3 locales**. Entering the exact EN/RU/zh-CN title and pressing Enter opened the correct Terminal row as the first result; both labels were present, and clicking Last then Home independently changed the on-disk setting. Seven existing stock checks also passed, including preparing a *named* local multiplexer tab for reattachment; that check did not launch a live multiplexer. Exact test names are in the stock excerpt. An independent run against the same test binary and a different temporary profile repeated network-off/Last, current-tab/missing and the RU settings check. The separate branch-policy/negative-controls work is independent evidence, not nine extra shell runs.

Use `sh reproduce.sh /path/to/motty /path/to/viva` with both exact objects available. The excerpts contain selected lines from the successful focused and stock runs, not complete logs; successful exit codes were recorded separately. A preliminary harness build used an incorrect Chinese locale constant and did not compile. No test result from that build is included.

## What to check with the reporter

1. Is this a built-in local terminal, an SSH tab, or a file panel? Do not apply a local terminal preference to a remote connection or a panel. For local, identify the shell and any custom shell arguments.
2. In Settings, search for the full title: English **Local terminal folder** → **Last folder**; Russian **Начальная папка локального терминала** → **Последняя папка**; simplified Chinese **本地终端起始位置** → **记住位置**. Default: **Home folder** / **Домашняя папка** / **始终主目录**.
3. In a disposable, built-in local terminal, `cd` to an existing test folder and wait for the next ordinary shell prompt. Quit with the tab still open, reopen and run `pwd` in the restored tab. Compare Home and Last folder. An unavailable folder cannot be restored. Do not equate opening an entirely new tab, explicitly reopening a manually closed tab, and restarting with an existing tab.
4. Ask separately what “resume” means for the CLI: restart in the same folder, recover a tool-managed conversation, or reattach an already-running process. Do not request private history. The folder preference is not a process or conversation saver. A configured startup command begins work again; an explicitly saved multiplexer tab has separate reattachment logic if its session exists.

## Why this test is scoped to a local shell

- [Default and new-tab choice](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/local_start.go#L8-L17): for Last folder a restored tab has its own saved folder; [a new tab](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/local_start.go#L59-L71) prefers the current built-in local tab, else the last known local folder. A caller that explicitly supplies a directory is a different case.
- [Trusted local directory reports](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/sftp_sync.go#L42-L83) are not the path displayed by just any program or nested shell. [Bash/Zsh integration](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/local_terminal.go#L171-L205) requires a recognized shell and no custom arguments for this shim.
- [Startup](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/local_start.go#L92-L108) starts restored local sessions without a network login. [Home](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/connection.go#L1014-L1018) intentionally discards the restored local folder when connecting. [The Unix PTY backend](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/localshell/backend_unix.go#L26-L45) starts a new process and uses home for no requested directory.
- [Persistence](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/persist.go#L2297-L2317) distinguishes the working directory from a workspace startup command and multiplexer name.

## Optional settings help for review, not a change to the default

Today the [visible setting](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/local_start.go#L43-L50) and [search entry](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/settings_search.go#L639-L645) carry no description.

- EN: “Last folder opens new local tabs in the current or last known local folder. Reopened tabs use their own saved folders when available. This setting does not resume programs.”
- RU: «Если выбрать „Последняя папка“, новые локальные вкладки откроются в текущей или последней известной локальной папке. Восстановленные вкладки откроются каждая в своей сохранённой папке, если она доступна. Эта настройка не возобновляет работу программ.»
