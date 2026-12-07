# Tasks

## 1. Summary names and the rename

- [x] 1.1 Make `summaryPath` write `<scope>-<key>.md`, make `periods` and `children` parse names by the scope prefix and still accept bare names, and link child summaries with `portableLink`. Verify with tests in `summary_test.go` for a scope named `git-multistage` and for a month that lists `[[desktop-2026-11-30]]`.
- [x] 1.2 Add `renameSummaries` as the design describes and call it in `syncLocked` after each tidy. Verify with `sync_test.go` cases: current 0.6.0 summaries are renamed and none is due afterwards, a stale day stays stale, a renamed project folder renames its summaries, and an existing prefixed target wins over the old file.
- [x] 1.3 Make `check` report summaries with an old name, and update the summary layout in `README.md` to `<scope>-<key>.md`. Verify that `mise run check` passes.

## 2. Archive list

- [x] 2.1 Replace `archiveDir` with an archive list parsed by `filepath.SplitList`: base names as archive names, duplicate names fail, and only the first entry is created or cloned. Verify with `archive_test.go` cases for one entry, two entries, empty entries, duplicate names, and a missing second archive.
- [x] 2.2 Document the `ZETTEL_HOME` list and its separator in the README settings table and in the `usage` text in `main.go`. Verify that `zettel --help` shows it and that `mise run check` passes.

## 3. Resolution across archives

- [x] 3.1 Extend `resolve` to run its steps over the scopes of every listed archive, return the archive with the scope, and report a tie across archives as ambiguous. Verify with `project_test.go` cases: an owner pattern in one archive's `inbox/project.toml`, an exact entry beating another archive's pattern, a tie across archives, and a tie inside one archive still going to its inbox.
- [x] 3.2 Add `--archive` to `new`, `where`, `find` and `file`, and make `--project` look only inside the resolved archive. Verify with `commands_test.go` cases for `--archive` with `--project`, and for an unknown archive name listing the names.
- [x] 3.3 Make `new` and `file` refuse an ambiguous or missing archive and write nothing, make `file` refuse a source another archive claims, and make read commands warn and use the default archive. Verify with `commands_test.go` cases for each.
- [ ] 3.4 Print the `archive:` line in `new`, `file`, `where` and `find` when more than one archive is listed, and nothing extra with one archive. Verify with a test comparing single-archive output to the 0.6.0 output, and a test for the line's reason.
- [ ] 3.5 Add `--archive` to the `usage` text and the README usage section. Verify with `zettel new --help`.

## 4. Commands over every archive

- [ ] 4.1 Run `sync`, `summarize` and `check` over every listed archive that exists, each with its own lock and settings, heading the output per archive and joining errors. Verify with `sync_test.go` cases for two archives with their own remotes, one remote offline with and without `ZETTEL_REQUIRE_PUSH=1`, and one summarizer per archive.
- [ ] 4.2 Add `find --all-archives`, which prints one ranked group per archive. Verify with a `search_test.go` case over two archives.
- [ ] 4.3 Keep inbox filing on sync inside one archive, and add the cross-archive checks to `check`. Verify with `sync_test.go` and `commands_test.go` cases for an overlapping exact entry, an entry under another archive's pattern, and a note whose `repo` resolves to another archive.
- [ ] 4.4 Add `--all-archives` to the `usage` text and the README usage section. Verify with `zettel find --help`.

## 5. Skills

- [ ] 5.1 Update `skills/zettel-write/SKILL.md` for the `archive:` line, the refusal, and `--archive` only when the user names an archive. Verify that each "Capture skill" scenario in the delta spec has a matching instruction.
- [ ] 5.2 Update `skills/zettel-search/SKILL.md` to widen to `--all-archives` and to cite the archive when more than one is listed. Verify the same way against the "Recall skill" scenarios.

## 6. Release

- [ ] 6.1 Bump the version to 0.7.0 in `cmd/zettel/main.go`, `.claude-plugin/marketplace.json`, `.claude-plugin/plugin.json`, `.codex-plugin/plugin.json` and `amp/zettelkasten/index.ts`, and say in the README that every machine of an archive needs 0.7.0 before its first sync. Verify that `version_test.go` and `mise run check` pass.
- [ ] 6.2 On klap1-mac, run 0.7.0's `zettel check` and then `zettel sync` on `~/Desktop/repos/zettelkasten` with `ZETTEL_HOME` unchanged. Verify that every summary file (202 on 2026-12-07) is renamed in one pushed commit, `zettel check` reports no due summaries, and `zettel summarize` prints `0 summaries written`.

## Workflow follow-up

- With the user's approval only: rename `chrisfls/zettelkasten` to `chrisfls/timeline-zettelkasten`, move `kxress/zettelkasten` to Forgejo, move the non-Timeline projects between archives, upgrade kdsk0-win11 and klap0-devuan, and set the two-folder `ZETTEL_HOME` on each machine, in `~/.claude/settings.json`, and in the amp-runner plist.
- Archive the change after review.
