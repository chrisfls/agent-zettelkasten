---
root: true
targets: ["*"]
description: How an agent plans, commits and pushes work in the agent-zettelkasten repository.
---

# Working in the agent-zettelkasten repository

`zettel` is a Go CLI for a Git-synced Markdown Zettelkasten, and `skills/` holds the skills that the Claude Code, Codex and Amp plugins ship. Edit those skills directly; `.rulesync/` is only this repository's own agent setup.

## Plan every change with OpenSpec

Every change starts as an OpenSpec change in `openspec/changes/`, including code, tests, CI, skills and tooling. The specs of current behavior are in `openspec/specs/`.

- Plan the change with the `openspec-propose` skill: a proposal, spec deltas, a design when needed, and tasks. A change that alters no behavior sets `skip_specs: true` in its `.openspec.yaml`.
- Show the artifacts to the user, and stop. Edit nothing outside `openspec/changes/<name>/` before the user approves.
- After approval, implement with `openspec-apply-change`, and archive with `openspec-archive-change` once every task is done.
- Write behavior in specs only, and add no documentation files. `README.md` holds the overview, the install, the plugin installs, the usage reference and the contributing commands.

The skills run the `openspec` CLI, which `mise.toml` pins to the version of the skills' ref in `rulesync.jsonc`. Bump both together.

## Check, commit and push often

- Run `mise run check` before committing code. Keep one change in each commit, such as a fix and its test.
- Keep the version in `cmd/zettel/main.go` and every plugin manifest the same; a test checks it.
- Stage and commit only with `git multistage` (`add`, `rm`, `commit`). Do not run `git add`, `git commit`, `git rm`, `git mv`, `git stash`, `git restore`, `git reset`, `git checkout` or `git switch`.
- Push after each commit. Do not force-push. If the push is rejected, stop and report it instead of pulling or rebasing.
- Never create a tag without the user's go-ahead: a tag publishes a release.
