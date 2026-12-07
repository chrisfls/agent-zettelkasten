# Proposal

## Why

Amp can run agents in three places: the Amp CLI on the Mac, Amp orbs and Amp runners. Only the Mac has the skills, the `zettel` binary and the archive. An orb is a remote machine that cannot read the Mac's files and can disappear at any time, so a note written there is lost unless it reaches GitHub. Today the first `zettel` command on a fresh machine creates an empty archive with no remote, a failed push is only a warning, and `zettel summarize` calls `claude`, which orbs do not have.

## What Changes

- The first command on a machine with no archive clones `ZETTEL_REMOTE_URL` when it is set, instead of creating an empty archive.
- A strict push mode, `ZETTEL_REQUIRE_PUSH=1`: a command that changed the archive exits nonzero when its push to `origin` fails or `origin` is missing, after doing its local work and printing its normal output. The default is unchanged.
- An Amp plugin, `amp/zettelkasten/index.ts`, that acts only on `session.start` and only in an orb. On the Mac CLI and on runners it does nothing, and those machines are set up like the Mac. It installs `zettel` at the plugin's version, puts a `zettel` wrapper on `PATH` that sets `ZETTEL_HOME`, `ZETTEL_REMOTE_URL`, `ZETTEL_REQUIRE_PUSH` and `ZETTEL_SUMMARIZER`, makes sure the archive exists with the expected `origin`, and pushes commits that a resumed orb left unpushed. It never prompts or reminds the agent.
- A release task that publishes `skills/zettel-write` and `skills/zettel-search` to the Amp User Skills repository, and the plugin to the Amp User Plugins repository. It changes only those paths and never force-pushes.
- The plugin sets `ZETTEL_SUMMARIZER` to an Amp execute-mode command on orbs. The Mac default stays `claude -p`.
- The version test covers the plugin's version. Release v0.5.0, and add an Amp section to `README.md`.

## Capabilities

### New Capabilities

- `amp-plugin`: the Amp bootstrap plugin. When it runs, what it installs, how the agent's shell commands get the archive settings, the orb summarizer, and what it never does. The `summaries` spec does not change, because `ZETTEL_SUMMARIZER` already replaces the default command.

### Modified Capabilities

- `sync`: the new "Clone on first use" clones `ZETTEL_REMOTE_URL` when the archive is missing, and "Implicit Git setup" defers to it. "Never block" gains the strict push exception.
- `agent-plugin`: "No hooks" allows the Amp `session.start` bootstrap. "Harness installs" replaces `amp skill add` with the User Skills and User Plugins repositories. "One version" covers the Amp plugin.

## Impact

- Go: `cmd/zettel/archive.go` (`openUserArchive`), `cmd/zettel/git.go` (sync error result), `cmd/zettel/commands.go` and `cmd/zettel/main.go` (exit codes in strict mode), and their tests, `cmd/zettel/version_test.go`.
- New: `amp/zettelkasten/index.ts`, a release task in `mise.toml` with its script, and a README section.
- Outside this repository: the Amp User Skills and User Plugins repositories, and the v0.5.0 GitHub release. Each push there and the tag need Chris's go-ahead.
- The archived `project-folders` change left its task 11.3, "Tag v0.4.0", open. The v0.4.0 release of 2026-12-06 covers it.
