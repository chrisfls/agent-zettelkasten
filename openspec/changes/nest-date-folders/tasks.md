# Tasks

## 1. Check the archive before changing code

- [x] 1.1 In `~/repos/zettelkasten`, run `git status --porcelain`, `find . -path ./.git -prune -o -type d -name summaries -print` and `grep -rn 'summaries/' --include='*.md' .`, and verify the tree is clean, no `summaries` folder exists and no note or topic links a summary path (all three print nothing). Nothing is written.

## 2. New layout in code and tests

- [x] 2.1 Change `scope.dayDir` to `2006/2006-01/2006-01-02`, `scope.summaryPath` to nest daily summaries by `yyyy/yyyy-mm`, and the layouts of `scope.periods` to the last segment only (`2006-01-02`, `2006-01-02.md`, `2006-01`); update the old paths in `archive_test.go`, `commands_test.go`, `git_test.go`, `links_test.go`, `markdown_test.go`, `scope_test.go`, `summary_test.go`, `sync_test.go` and `vault_test.go`; verify `go test ./cmd/zettel` passes and `grep -rnE '20[0-9]{2}/[0-9]{2}/[0-9]{2}' cmd` finds nothing.
- [x] 2.2 Add tests that a note at 23:59:59.999 UTC is created in its UTC day folder, that `zettel check` reports a note left at `zettels/<yyyy>/<mm>/<dd>/` as not matching a UTC timestamp, and that a daily summary is written at `summaries/daily/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>.md` and found by `periods`; verify the new tests pass.
- [x] 2.3 Run `mise run check` and verify it exits 0.

## 3. Docs

- [x] 3.1 Change the layout block of `README.md` and step 3 of `docs/migrating-vaults.md` to the new paths; verify `grep -rnE 'yyyy/mm' README.md docs` prints nothing and the `README.md` block matches the paths `zettel new` writes in a scratch archive.

## 4. Migrate `~/repos/zettelkasten` and the installed binary

- [x] 4.1 Build `go build -o ~/.local/bin/zettel ./cmd/zettel` from the commit of group 2 and verify `zettel --version` prints `0.4.0` and `zettel check` in a scratch archive exits 0.
- [x] 4.2 Write `~/scratch/zk-migration/relayout.py` as described in `design.md` decision 3, outside this repository, and verify a dry run on a scratch copy of three notes lists three moves and a copy with a mismatched date, a non-ID name or a taken destination stops with no change.
- [x] 4.3 In `~/repos/zettelkasten`, count notes with `find . -path '*/zettels/*' -name '*.md' | wc -l`, verify the tree is clean and `git rev-parse HEAD origin/master` match, run the script as a dry run and then with `--apply`, then run `zettel sync` with `ZETTEL_HOME=~/repos/zettelkasten`.
- [x] 4.4 Verify the migration: the same note count; `git show -M --name-status HEAD` lists only `R100` lines; `find ~/repos/zettelkasten -type d -path '*/zettels/[0-9][0-9][0-9][0-9]/[0-9][0-9]'` finds nothing; `zettel check` exits 0; the tree is clean; `git rev-parse HEAD origin/master` match.
- [x] 4.5 In `~/Desktop/rulesync`, change the `~/.local/bin/zettel` exception of `.rulesync/rules/agent-config-source.md` to the new commit of `agent-zettelkasten`, run `bin/rulesync-deploy`, commit on `master` and push; verify `git -C ~/Desktop/rulesync status` is clean and the generated `~/.codex/AGENTS.md` names the new commit.

## Workflow follow-up

- Archive `project-folders` first. Its requirements are the ones this change modifies, and `openspec archive` refuses the `archive`, `project-folders` and `summaries` deltas until then.
- Archive this change, then verify the main `archive`, `project-folders`, `summaries` and `sync` specs show the new paths.
- Create no tag. The user decides when to tag a release.
