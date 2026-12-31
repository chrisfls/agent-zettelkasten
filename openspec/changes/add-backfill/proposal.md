# Proposal

## Why

Agents write notes while they work, but not everywhere. An Amp orb must not reach the archive, because everyone who can write in its thread can read what the orb can read, and a private thread can be shared later. The Amp plugin of 0.5.0 does the opposite: it clones the whole archive into every orb. What happens in orbs, and any task whose agent forgot its note, is then missing from the daily summaries.

## What Changes

- A new command, `zettel backfill`, reads the user's own activity on GitHub and Amp from the user's computer and writes the notes that are missing. It is a complement: the agent that does the work still decides what to record.
- It runs only for an archive that turns it on, on one machine, in `zettel.local.toml`.
- The model that writes the notes has no tools, sees only text, and gets the day's notes so that it does not repeat them.
- A machine that was off for days catches up on the next run, one day at a time, without writing anything twice.
- Each note it writes keeps the time and repository of the activity and carries its URL in `metadata.backfill`, so that agents read it as a report.
- **BREAKING**: the Amp plugin and the `publish-amp` task go away. An orb gets no archive, no `zettel` and no notes skill. Amp on a computer installs the two skills with `amp skill add`, as other harnesses do.
- The README, the specs and the tests use neutral names in their examples.

## Capabilities

### New Capabilities

- `backfill`: which activity is read, when, what the model may see, what the notes look like, and how a run resumes.

### Modified Capabilities

- `amp-plugin`: every requirement is removed.
- `agent-plugin`: "No hooks" loses the Amp exception, "Harness installs on a computer" replaces "Harness installs" and drops the publish task, "One version" loses the Amp plugin, and "Recall skill" says how to read a backfilled note.

## Impact

- Go: a new `cmd/zettel/backfill.go` with its GitHub and Amp readers, `cmd/zettel/config.go` (the `[backfill]` table), `cmd/zettel/main.go`, `cmd/zettel/summary.go` (the command runner is shared), `cmd/zettel/version_test.go`.
- Removed: `amp/zettelkasten/`, `scripts/publish-amp.sh` and the `publish-amp` task in `mise.toml`.
- `skills/zettel-search/SKILL.md` and `README.md`.
- At run time, `backfill` needs `gh` and `amp`, each signed in, only for the sources that are turned on.
- Outside this repository: the user schedules the daily run. The copies of the skills and the plugin that `publish-amp` once pushed to Amp are the user's to delete.
