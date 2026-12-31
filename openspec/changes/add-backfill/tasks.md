# Tasks

## 1. Leave orbs without the archive

- [ ] 1.1 Delete `amp/zettelkasten/`, `scripts/publish-amp.sh` and the `publish-amp` task in `mise.toml`, and take the Amp plugin out of `version_test.go`. Rewrite the README's Amp section for a computer only, with `amp skill add`, and drop `publish-amp` from Develop. Verify that `mise run check` passes and that `git grep -n "publish-amp\|amp/zettelkasten"` finds only `openspec/`.
- [ ] 1.2 Use neutral names, such as `acme` and `work-zettelkasten`, in the examples of `README.md`, `cmd/zettel/*_test.go` and `openspec/specs/`. Verify that the tests pass and that a search for the old names finds none in those files.

## 2. Activity readers

- [ ] 2.1 Add the `[backfill]` table with `sources` and `command` to `zettel.local.toml`, and report unknown sources in `check`. Verify with `config_test.go` cases for both keys, a missing table and an unknown source.
- [ ] 2.2 Add the GitHub reader. Verify with a fake `gh` on `PATH` that covers an opened, a merged and a reviewed pull request, a review from outside the window, an issue, a commit pushed late, and an HTTP failure.
- [ ] 2.3 Add the Amp reader. Verify with a fake `amp` that covers paging past 100 threads, tool blocks left out, new messages only, a shared thread, a thread without a repository, and an export that lacks a needed field.
- [ ] 2.4 Route each item to its archive and project, and name the skipped repositories. Verify with tests for a claimed, an unclaimed and another archive's repository.

## 3. Writing the notes

- [ ] 3.1 Share the command runner with `summarize`, build the prompt for an archive and day, and parse the reply. Verify with tests for redaction, an empty array, an unknown key, a missing title, a tag outside the set, and the split over 300,000 characters.
- [ ] 3.2 Add `zettel backfill` with `--since` and `--dry-run`: day by day from the position, notes at the activity's time, position moved after the commit. Verify with tests for five missed days, one source failing, a second run with nothing new, a lost position file, and two runs at once. Document the command, the `[backfill]` table and what the model gets in the README and the usage text.
- [ ] 3.3 Run `--dry-run` over the same seven real days with Haiku and with Sonnet, on the user's computer. Count the notes that are wrong, repeated or missing, show the user the counts, and set the default command. Keep the output out of the repository.

## 4. Skills and release

- [ ] 4.1 Tell `skills/zettel-search/SKILL.md` how to read a note with `metadata.backfill`. Verify against the "Backfilled notes are reports" scenario.
- [ ] 4.2 Bump the version to 0.8.0 in `cmd/zettel/main.go` and every manifest. Verify that `version_test.go` and `mise run check` pass.

## Workflow follow-up

- The tag `v0.8.0` needs the user's go-ahead.
- After the release, the steps in the design's Migration Plan run on the user's computer.
