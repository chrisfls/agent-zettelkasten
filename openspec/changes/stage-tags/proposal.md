# Proposal

## Why

The seven front matter tags mix two questions: what a note states, and where the work it tracks stands. Measured on the 1253 notes of `~/Desktop/repos/zettelkasten`, `progress` and `decision` cover 65% of notes and `idea` covers 2%. 73 notes with "fix" in the title carry no `problem` and `discovery` pair, and 19 of 46 sampled `discovery` and `reference` notes are ambiguous, because both hold facts an agent looks up again. An agent cannot list the open work with `zettel find --tag question`, because only 77 of the 251 notes that wait on something carry `question`.

## What Changes

- **BREAKING**: The tag set is eight values in two families. The kinds say what a note states: `decision`, `problem`, `fact` and `procedure`. The stages say where the work the note tracks stands: `ongoing`, `waiting`, `done` and `dropped`. A note holds at most one stage and may hold a stage with no kind.
- **BREAKING**: `discovery` and `reference` become `fact` (what is true) and `procedure` (ordered steps to run again). `question` and `idea` become `waiting`. `progress` becomes `ongoing` or `done`. The five old names leave the set with no alias, so `new` rejects them and `sync` warns and `check` reports them like any value outside the set.
- `new` rejects a second stage. `sync` warns and `check` reports a zettel with two stages.
- The v0.3 conversion copies only hashtags that are in the new set, and `#checkpoint` no longer becomes a tag.
- A note leaves `waiting` or `ongoing` by editing the same note: swap the stage tag and add one outcome line. A linked note is written only when the answer is itself a decision or a fact.
- `README.md`, the `zettel-write` and `zettel-search` skills and the test fixtures use the new set.
- A one-off script, outside the CLI and not committed to this repository, retags `~/Desktop/repos/zettelkasten`. Rules map most notes. Agents retag the notes that need judgment, and the user reviews a sample. No migration code stays in the CLI.

This change builds on `project-folders` and `nest-date-folders`, which have not been archived and define the requirements that this change modifies. Archive them first.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `archive`: the tag set, the one-stage rule, its warnings and reports, the v0.3 conversion, and the scenarios that name an old tag.
- `agent-plugin`: the tags guide, which tells agents how to tag a fixed bug and how to close work.

## Impact

- Code: `cmd/zettel/tags.go` (set, meanings, guide, `newTags`, `zettelTagIssues`, `convertOld`) and the tests and fixtures that name an old tag (`cmd/zettel/*_test.go`, `cmd/zettel/testdata/vault/`).
- Docs and skills: `README.md`, `docs/migrating-vaults.md`, `skills/zettel-write/SKILL.md`, `skills/zettel-search/SKILL.md`.
- Data: every note of `~/Desktop/repos/zettelkasten` whose tags change, about 1000 of 1253 by the research estimate.
- The change ships with the unreleased 0.4.0. No tag is created.
