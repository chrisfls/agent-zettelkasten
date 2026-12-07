# Design

## Context

See proposal.md for the motivation. The code that this change touches today:

- `archiveDir` (`cmd/zettel/archive.go:51`) reads one folder from `ZETTEL_HOME`, else `Documents/zettelkasten`, and `run` (`cmd/zettel/main.go`) opens that one archive before every command.
- `archive.resolve` (`cmd/zettel/project.go:306`) resolves a scope: `--project`, inside the archive, repository entries over every scope (branch, exact, pattern), local paths deepest first, else the inbox. A tie between scopes at one step goes to the inbox with a warning.
- The Git lock (`.git/zettel.lock`), the index (`.git/zettel/index.db`) and `FETCH_HEAD` already live in each archive's `.git`, so two archives never share them.
- `scope.summaryPath` (`cmd/zettel/summary.go:79`) names a summary by its period key alone. `scope.children` links days and months by their path from the root, and `scope.periods` parses file names with the layouts `2006-01-02.md`, `2006-01.md` and `2006.md`.
- `archive.syncLocked` (`cmd/zettel/git.go:93`) tidies what changed, commits, merges, tidies what the merge brought, commits and pushes.

The CLI must keep working on Windows, macOS and Linux.

## Goals / Non-Goals

**Goals:**
- One resolution rule decides both the archive and the scope, so the two never disagree.
- A single-archive setup gives the same output, byte for byte, as 0.6.0, except for the summary renames.
- The summary rename makes no summary due and calls no model.

**Non-Goals:**
- Moving notes between archives. `check` reports a misplaced note, and the user moves it by hand.
- A per-archive remote setting. Each archive's remote is its own `origin`, set when it is cloned.
- Keeping 0.6.0 and 0.7.0 working on one archive at the same time. See Risks.

## Decisions

### Splitting `ZETTEL_HOME`

`filepath.SplitList` splits it, so the separator is `;` on Windows and `:` elsewhere, as for `PATH`. Empty entries are dropped and each entry goes through `filepath.Abs`.

- Alternative: `;` everywhere. It reads the same on every machine, but a bare `;` ends a command in POSIX shells and needs quoting in every `export`, and a Windows path holds `:` after the drive letter, which rules out `:` everywhere.
- An archive is named by `filepath.Base` of its folder. That keeps the names short in output and in `--archive`. Two entries with the same base name fail every command, because `--archive` could not tell them apart.

### One resolution across archives

`resolve` gains an outer loop. It loads the scopes and project configs of every listed archive that exists, then runs the steps it runs today over all of them together:
1. `--archive`, which limits the candidates to one archive.
2. `--project`.
3. Inside an archive folder.
4. Repository entries: branch, then exact, then pattern.
5. Local paths, deepest first.
6. The default archive's inbox.

At a step with several matches:
- If all matches are in one archive, today's rule applies: that archive's inbox, with a warning.
- If the matches span archives, the result is ambiguous. `new` and `file` refuse. Read commands warn and use the default archive.

The result carries the archive with the scope.

- An archive's claims are therefore just its scopes' entries. `inbox/project.toml` already resolves a repository to the inbox, so a pattern there, such as `github.com/timeline-holdings/*`, claims an owner for that archive.
- Alternative: a separate claims list in `zettel.toml` and `zettel.local.toml`. It adds two keys and a second resolution pass that can pick a different archive than the scope match would. I rejected it for that reason.
- Alternative: match the remote owner implicitly from the archive's own remote. That ties routing to where the archive is hosted, which changes when `kxress/zettelkasten` moves to Forgejo.

`--project` without `--archive` looks the name up in the archive that the current folder resolves to. It does not search other archives, so `core` in one archive never picks up `core` in another.

### Commands over several archives

`run` builds an `archives` list:
- `new`, `where`, `file` and the default `find` use the resolved archive.
- `sync`, `summarize`, `check` and `find --all-archives` loop over every archive that exists. Each one is locked, synced, summarized or checked on its own, and errors are joined at the end so that one offline archive does not stop the others.
- When more than one archive is listed, each block of output starts with `archive: <name> (<folder>)`. The `archive:` line from resolution adds `, <reason>`.
- With one archive, no `archive:` line is printed. That keeps 0.6.0 output for single-archive users.

A listed archive whose folder has no `.git`:
- The default archive is created or cloned as today.
- Any other is skipped with a warning, or is an error for `new` and `file`. Its claims are unknown while it is missing, so a write could land in the wrong archive.

### Summary names

`summaryPath` writes `<scope>-<key>.md`.

- `periods` and `children` parse a name by cutting the `<scope>-` prefix and parsing the rest with the level's layout. This works for scope names that contain `-`, because the prefix is the known scope name, not a split on `-`.
- Both functions also accept the old bare names, so the rename can find them.
- `children` links a summary with `index.portableLink`, which returns the bare name when it is unique, so child lists read `[[desktop-2026-11-30]]`.

### Rename migration

`renameSummaries` runs in `syncLocked` after each tidy and before each commit, both for local changes and for what a merge brought. A 0.6.0 machine can push old names at any time, so the rename has to run after merges too. For each scope it walks the levels in order, days, then months, then years:

1. For each summary whose name does not match `<scope>-<key>.md`, compute the old hash, rename the file with `os.Rename` (Git sees the rename on `add --all`), and remember `old link → new link` and `old hash → new hash`.
2. If the target name already exists, keep the target and delete the old file. The prefixed file was written by 0.7.0 and is at least as new.
3. In each parent summary, rewrite the matching child list lines. Rewrite the link always. Replace the hash only when the recorded hash equals the child's old hash.

Days list notes by ID, so renaming a day does not change its content or its hash. Renaming a month does change the month: its `#### Days` links are rewritten, so its hash changes. That is why the years step must replace a recorded hash only when it matched the month's hash before the rewrite. A summary that was stale before the rename stays stale.

The same pass handles a renamed project folder, because the expected prefix comes from the current folder name.

### Cross-archive checks

`check` builds one claim table from every archive's entries and reports:
- An exact entry listed in two archives.
- An entry in one archive that a pattern in another archive matches.
- A note whose `repo` resolves, through the same table, to an archive other than the one it is in.

These checks only read files, as `check` does today.

## Risks / Trade-offs

- [A 0.6.0 machine on an archive that 0.7.0 has renamed sees no summaries under the old names, considers them due and writes `2026-11-30.md` again with a model call.] → The release notes and README say to upgrade every machine of an archive together. 0.7.0 then renames those files on its next sync and keeps the prefixed copy when both exist, so the cost is a wasted model call and no data loss.
- [A claim that only one machine knows, in `project.local.toml`, routes a folder to one archive on that machine and to the default archive on another.] → This matches how local paths already behave between projects, and `where` prints the reason.
- [The colon separator collides with `:` in a POSIX path.] → Such paths are rare in practice, and `PATH` has the same limit. The README states the separator.
- [Several archives multiply the cost of `sync` and `check`.] → Each archive is synced on its own, and read syncs still fetch at most once a minute per archive.

## Migration Plan

1. Release 0.7.0 with the version bump in every plugin manifest. Install it on every machine of an archive before running `sync` with it on any of them.
2. The first `sync` or `summarize` on each archive renames its summaries and pushes one commit. `zettel check` before that sync lists the old names.
3. Rollback: reinstalling 0.6.0 leaves the prefixed files in place. 0.6.0 does not read them and writes its own summaries again, which is the risk above.

After this change ships, and only with the user's approval:
- Rename `chrisfls/zettelkasten` to `chrisfls/timeline-zettelkasten`.
- Move `kxress/zettelkasten` to Forgejo.
- Move the non-Timeline projects between archives.
- Update `ZETTEL_HOME` on each machine.
