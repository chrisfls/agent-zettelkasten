# Tasks

## 1. Check the archive before changing code

- [x] 1.1 In `~/Desktop/repos/zettelkasten`, run `git status --porcelain`, `git rev-parse HEAD origin/master`, and count the notes and each tag of their front matter with a throwaway script. Verify the tree is clean, the two commits match, and record the note count (1253 at 2026-12-06) and the tag counts. Nothing is written.

## 2. The new set in code and tests

- [x] 2.1 Rewrite the set in `cmd/zettel/tags.go` as `decision`, `problem`, `fact`, `procedure`, `ongoing`, `waiting`, `done`, `dropped`, with the meanings of the `archive` spec, a `stageStart` constant, two families in `tagGuide` and the closing line "A fixed bug is problem, fact and done."; make `orderTags` write kinds first; verify `go build ./cmd/zettel` succeeds.
- [x] 2.2 Enforce one stage: `newTags` fails on a second stage and lists the set, and `zettelTagIssues` adds one issue per extra stage; verify the messages in tests.
- [x] 2.3 Change `convertOld` to copy only hashtags of the new set and to stop mapping `#checkpoint`; verify the `Old header form` scenario gives `tags: [decision]`.
- [x] 2.4 Update every test and fixture that names an old tag (`archive_test.go`, `bench_test.go`, `commands_test.go`, `frontmatter_test.go`, `index_states_test.go`, `links_test.go`, `queries_test.go`, `summary_test.go`, `sync_test.go`, `tags_test.go`, `vault_test.go`, `testdata/vault/`); verify `go test ./cmd/zettel` passes and `grep -rnwE 'discovery|question|idea|reference|progress' cmd --include='*.go' --include='*.md'` lists only summary code that means something else and the model vocabulary.
- [x] 2.5 Add tests for each new scenario of the `archive` spec: a kind with a stage ordered kinds first, a stage alone, two stages rejected by `new` and reported by `sync` and `check`, each retired name rejected by `new` and reported by `sync` and `check`, `--help` and `where` listing eight tags with meanings, and `find --tag waiting` listing only notes that carry it; verify the new tests pass.
- [x] 2.6 Run `mise run check` and verify it exits 0.

## 3. Docs and skills

- [x] 3.1 Change the tag table and the front matter example of `README.md`, the tag list at line 40 of `docs/migrating-vaults.md`, and the tag block, the example `--tag` line, the title table and the closing rule of `skills/zettel-write/SKILL.md` to the new set; verify `grep -rnwE 'discovery|question|idea|reference|progress' README.md docs skills` finds no old tag name.
- [x] 3.2 Add `--tag waiting` and `--tag ongoing` as the pending-work searches in `skills/zettel-search/SKILL.md`; verify the skill names both.
- [x] 3.3 Verify the `README.md` tag table and the `zettel --help` output list the same eight tags with the same meanings.

## 4. Retag `~/Desktop/repos/zettelkasten`

- [x] 4.1 Build `go build -o ~/.local/bin/zettel ./cmd/zettel` from the commit of groups 2 and 3 and verify `zettel --version` prints `0.4.0`.
- [x] 4.2 Write `~/scratch/zk-retag/retag.py` as described in `design.md` decision 6, outside this repository; verify on a scratch copy of 30 notes that a dry run lists each change and the judgment list, that `--apply` writes only the front matter `tags` line, and that a second run changes nothing.
- [x] 4.3 In a session of the archive's workspace, with the tree clean and `git rev-parse HEAD origin/master` matching, run the script as a dry run, record the counts of the rule-based changes and the judgment list, then run it with `--apply` and `zettel sync`; verify `git show --stat HEAD` changes only front matter lines and the note count is unchanged.
- [x] 4.4 Retag the judgment list in batches of at most 40 notes, each batch read from the notes' content by an agent and committed through `zettel sync`; verify after each batch that `zettel check` reports no tag problem for it.
- [ ] 4.5 Show the user 30 retagged notes, 10 from the rule-based changes and 20 from the judgment list, each with its old tags, new tags and title; wait for the user's reply and fix the notes the user names.
- [x] 4.6 Verify the result: the same note count as 1.1; `zettel check` exits 0; `grep -rnE '^tags:.*(discovery|reference|question|idea|progress)' ~/Desktop/repos/zettelkasten --include='*.md'` finds nothing; `zettel find --tag waiting` and `zettel find --tag done` each list notes; the tree is clean and `git rev-parse HEAD origin/master` match.
- [x] 4.7 In `~/Desktop/rulesync`, change the `~/.local/bin/zettel` exception of `.rulesync/rules/agent-config-source.md` to the new commit of `agent-zettelkasten`, run `bin/rulesync-deploy`, commit on `master` and push; verify `git -C ~/Desktop/rulesync status` is clean and the generated `~/.codex/AGENTS.md` names the new commit.

## Workflow follow-up

- Archive `project-folders` and `nest-date-folders` first. Their requirements are the ones this change modifies, and `openspec archive` refuses the `archive` and `agent-plugin` deltas until then.
- Archive this change, then verify the main `archive` and `agent-plugin` specs show the eight tags.
- Create no tag. The user decides when to tag a release.
