# Proposal

## Why

A note lives at `zettels/<yyyy>/<mm>/<dd>/<id>.md`, so the folder `03` could be a month or a day, and a file search for `2026-12` finds nothing. Each folder level should carry its own full date, so that a folder name, a search result or a link says which period it holds without the folders above it.

## What Changes

- **BREAKING**: A note is stored at `zettels/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>/<id>.md` instead of `zettels/<yyyy>/<mm>/<dd>/<id>.md`, for example `zettels/2026/2026-12/2026-12-03/20261203T155100123Z.md`.
- **BREAKING**: A daily summary is stored at `summaries/daily/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>.md` instead of `summaries/daily/<yyyy>/<mm>/<yyyy-mm-dd>.md`, so summaries nest like the notes they summarize. Monthly (`summaries/monthly/<yyyy>/<yyyy-mm>.md`) and yearly (`summaries/yearly/<yyyy>.md`) paths do not change.
- The CLI reads and writes only the new layout. `zettel check` reports a note left in the old layout as one whose folder does not match its UTC timestamp.
- A one-off script, outside the CLI and not committed to this repository, moves the notes of `~/repos/zettelkasten`, the only archive on the only machine that uses `zettel`. No migration code stays in the CLI.
- The `README.md` layout block, `docs/migrating-vaults.md` and the test fixtures use the new paths.
- `~/repos/zettelkasten`, the private archive, is moved to the new layout after the change is applied, with the rebuilt `zettel`.

This change builds on `project-folders`, which has not been archived and defines the requirements that this change modifies. Archive `project-folders` first.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `archive`: the note path in `Note format` and in the UTC-date scenarios of `Note creation`, `Local-time queries`, `Portable links` and `Link titles`.
- `project-folders`: the note path in `Project folders`.
- `summaries`: the daily summary path in `Child lists`.
- `sync`: the daily summary path in `Conflict handling`.

## Impact

- Code: `cmd/zettel/archive.go` (`dayDir`), `cmd/zettel/summary.go` (`summaryPath`, `periods`), and the tests that name old paths (`archive_test.go`, `commands_test.go`, `git_test.go`, `links_test.go`, `markdown_test.go`, `scope_test.go`, `summary_test.go`, `sync_test.go`, `vault_test.go`).
- Docs: `README.md`, `docs/migrating-vaults.md`.
- Data: a link written as the full path of an old daily summary stops resolving. The CLI never rewrites link targets in a body, and no note or topic links to a summary path in `~/repos/zettelkasten` today (to verify in task 1.1).
- The installed `zettel` at `~/.local/bin/zettel` is rebuilt, and the RuleSync exception for that binary names the new commit.
