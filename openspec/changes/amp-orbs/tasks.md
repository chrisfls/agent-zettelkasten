# Tasks

Every test uses a temporary archive and a local bare repository, never `~/Desktop/repos/zettelkasten`. Test data and prompts hold no client names or personal data.

## 1. Clone on first use

- [x] 1.1 Add a test in `cmd/zettel/archive_test.go`: an empty `ZETTEL_HOME` and `ZETTEL_REMOTE_URL` set to a bare repository holding one project make `zettel where` clone the remote, with `origin` set to it, and list that project. Verify: the test fails before 1.2
- [x] 1.2 Pass `ZETTEL_REMOTE_URL` to `initArchive` in `openUserArchive`, and name the remote in the creation message. Verify: the 1.1 test passes
- [x] 1.3 Add tests for an empty bare remote (`zettel new` commits on `master` and pushes) and an unreachable remote (nonzero exit, no archive folder, no note). Verify: `mise run check` passes
- [x] 1.4 Add `ZETTEL_REMOTE_URL` to the README's "Set up" section. Verify: the README names the variable and the clone

## 2. Strict push

- [x] 2.1 Add tests: with `ZETTEL_REQUIRE_PUSH=1` and the bare repository made unwritable, `zettel new` prints the note's path, exits nonzero and keeps the note committed locally. `zettel sync` with no `origin` exits nonzero. `zettel find` with an unreachable remote exits zero. Without the variable, each case exits zero as before. Verify: the strict cases fail before 2.2
- [x] 2.2 Return the sync error from every write command when `ZETTEL_REQUIRE_PUSH` is `1`, after its output, and make a missing `origin` an error in that mode only. Verify: the 2.1 tests and `mise run check` pass
- [x] 2.3 Add strict push to the README's "Sync" section. Verify: the README names `ZETTEL_REQUIRE_PUSH` and says the default is unchanged

## 3. Orb facts

- [x] 3.1 On a real orb with `amp -ox`, record: the OS and architecture, the directories on the agent shell's `PATH` that the agent's user can write, whether `gh` is signed in, whether `git ls-remote` and `git push --dry-run` reach `github.com/chrisfls/zettelkasten`, and whether `echo <prompt> | amp -x -m low` prints a reply. Print no environment value, token or `~/.env` content. Verify: each fact is written into design.md, and every decision that depends on a fact still holds or is updated with Chris's approval

## 4. Amp plugin

- [x] 4.1 Extend `TestVersionMatchesPlugins` to read `const VERSION` from `amp/zettelkasten/index.ts`. Verify: the test fails while the file is missing
- [x] 4.2 Write `amp/zettelkasten/index.ts`: the `AMP_ORB` check, the binary install with the checksum check, the wrapper, the archive steps and the redacted notifications from design.md. Verify: the 4.1 test passes, and `bun build --no-bundle amp/zettelkasten/index.ts` reports no errors
- [x] 4.3 Write `scripts/publish-amp.sh` and the `publish-amp` task in `mise.toml`. Verify: against two local bare repositories, one holding an unrelated skill, a run commits only the owned paths, a second run commits nothing, a run after the remote moved on keeps the remote's commits, and a push the remote rejects stops the task with a nonzero exit
- [x] 4.4 Add the Amp section to the README: the Mac, orbs, runners, `ZETTEL_REMOTE_URL`, strict push, the orb summarizer, GitHub access from an orb (the Amp GitHub connection with the Amp app on both repositories), and `mise run publish-amp` under "Develop". Replace the `amp skill add` line. Verify: every command in the section runs as written

## 5. Release and orb checks

- [ ] 5.1 With Chris's go-ahead, tag `v0.5.0` and push the tag, after bumping the version in `cmd/zettel/main.go`, the three plugin manifests and the Amp plugin. Verify: the release workflow passes and the release lists the six archives and `checksums.txt`
- [ ] 5.2 With Chris's go-ahead, run `mise run publish-amp`. Verify: `git log -1 --stat` in each Amp repository shows one commit that touches only the owned paths
- [ ] 5.3 Run `amp -ox --plugin-ready-timeout 60 "run zettel where and print its output"`. Verify: the thread shows the archive with Chris's projects, and the plugin's log shows `session.start` finished before the first tool call
- [ ] 5.4 In an orb thread, list the skills, and write a test note with a neutral title. Verify: both skills are listed, the note is on GitHub, and a second write deletes it and pushes the deletion
- [ ] 5.5 In an orb with one summary due in a temporary archive with its own bare repository, run `zettel summarize` with the plugin's `ZETTEL_SUMMARIZER`. Verify: one summary is written and nothing is due afterwards

## Workflow follow-up

- Archive the change with `openspec-archive-change` once every task is done.
