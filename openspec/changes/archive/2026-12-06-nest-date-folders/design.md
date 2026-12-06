# Design

## Context

See proposal.md for why. Today a note's folder comes from one line, `scope.dayDir` (`cmd/zettel/archive.go:70`), which formats the UTC date as `2006/01/02`. A daily summary's path comes from `scope.summaryPath` (`cmd/zettel/summary.go:79`), and `scope.periods` (`cmd/zettel/summary.go:161`) finds the periods that exist by globbing `zettels/*/*/*` and `summaries/daily/*/*/*.md` and parsing the last path segments with the layouts `2006/01/02` and `2006-01-02.md`. `scope.check` and `scope.count` (`cmd/zettel/archive.go:160`, `:195`) accept a file as a note only when `notePath` of its ID equals its path. Nothing else builds a date path: `fileInbox` moves an inbox note to a project at the same relative path.

`zettel check` reports a note whose name or folder does not match its UTC timestamp, so after this change it reports a note left in the old layout until it is moved.

## Goals / Non-Goals

**Goals:**
- Every folder name under `zettels/` and `summaries/daily/` is a full date prefix of the one below it.
- `~/repos/zettelkasten` moves to the new layout with no change to note content.

**Non-Goals:**
- No change to note IDs, front matter, monthly or yearly summary paths, or `project.toml`.
- No rewrite of link targets in a body. The CLI never does that.
- No migration code in the CLI and no reading of the old layout: the user is the only user and has one machine, so a one-off script does the move.

## Decisions

**1. Name the date folders `<yyyy>/<yyyy-mm>/<yyyy-mm-dd>`.** `dayDir` formats with `2006/2006-01/2006-01-02`, which Go's `time.Format` accepts because it prints each element independently. `Parse` is not used on that layout: `periods` keeps its `n`-segment trick and takes only the last segment, so the layouts become `2006-01-02` (daily notes), `2006-01-02.md` (daily summaries) and `2006-01` (the month folders of daily summaries). The folder above a day is not parsed, so a mismatch between a day folder and its parents shows up in `check` through `notePath`, as today.

**2. Nest daily summaries the same way, and leave monthly and yearly alone.** `summaryPath` returns `summaries/daily/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>.md`. `summaries/monthly/<yyyy>/<yyyy-mm>.md` and `summaries/yearly/<yyyy>.md` already name their full period, so they stay. The monthly summary's children directory is `Dir(summaryPath(daily))`, which follows the new path with no further change. Alternative: leave summaries at `<yyyy>/<mm>/` and change only `zettels/`. Rejected because `summaries/daily/2026/12/` has the same ambiguity as the folders this change removes. The user chose this over leaving summaries at `<yyyy>/<mm>`.

**3. Move the existing archive with a one-off script, not with CLI code.** The script is `~/scratch/zk-migration/relayout.py`, is not committed to this repository, and runs once. For each `<scope>/zettels/NNNN/NN/NN/<id>.md` it parses the ID and requires its UTC date to equal the three folder names, then renames the file to `<scope>/zettels/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>/<id>.md` with `os.rename`, removes the folders it empties, and stops before any change when a destination exists, a name is not an ID, a date disagrees with its folders, or a `summaries` folder holds files (the archive has none, and the script moves no summary). It prints what it would do unless given `--apply`. The next `zettel sync` runs `git add --all` and commits the renames. Alternatives: a `relocate` step in `zettel sync` that also fixes other machines and old clones, which adds a permanent code path for a layout change that touches one archive; or a `zettel migrate` command, rejected for the same reason.

**4. Moved files are changed files for `tidy`.** `changedFiles` reads `git status`, which lists the new paths as untracked, so `tidy` runs over every moved note. Tidy rewrites only strict front matter and line endings, so a note that already passes `zettel check` keeps its bytes, and Git records a 100% rename. A note that did not pass gets tidied in the same commit, as it would on any edit.

## Risks / Trade-offs

- [A link in a note or topic that names a daily summary by full path breaks] → The CLI never edits link targets in a body. Task 1.1 checks that `~/repos/zettelkasten` has no summaries and no such link, and the `zettel-write` skill links notes by ID, which does not change.
- [The old binary reads the new layout, or writes an old path] → The old binary reports the new notes in `check` and skips them in summaries, and a note it writes lands at the old path, where only the script would move it. Rebuild `~/.local/bin/zettel` before the script runs, and use no other build against the archive afterwards.
- [The script moves a file it should not] → It checks every ID against its folders, runs as a dry run first, and the archive is clean and pushed, so `git revert` of the sync commit restores the old paths.

## Migration Plan

1. Land the code and spec changes; run `mise run check`.
2. Rebuild `zettel` into `~/.local/bin/zettel`.
3. Run the script on `~/repos/zettelkasten`, which is clean and pushed: first as a dry run, then with `--apply`.
4. Run `zettel sync`, which commits and pushes the renames.
5. Confirm the commit holds only renames, `zettel check` passes and the note count is unchanged.
6. Record the new commit of the binary in the RuleSync exception.

Rollback: `git revert` of the sync commit in `~/repos/zettelkasten` restores the old paths, and the old binary is rebuilt from `71e6001`.
