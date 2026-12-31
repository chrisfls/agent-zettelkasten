# Spec Delta

## Purpose

How `zettel backfill` turns the user's own activity on GitHub and Amp into the notes that no agent wrote, so that summaries stay complete when work ran where the archive is out of reach.

## ADDED Requirements

### Requirement: Backfill on request
`zettel backfill` SHALL read the user's activity from the sources that an archive turns on and write notes only for what no note of that archive records. No other command SHALL read those sources. `--dry-run` SHALL print the notes and write nothing.

#### Scenario: Work without a note
- **WHEN** a thread fixed a bug yesterday, no note mentions it and `zettel backfill` runs
- **THEN** a note about the bug, its cause and the fix is in the archive, committed

#### Scenario: Work with a note
- **WHEN** an agent already recorded yesterday's decision with `zettel new` and `zettel backfill` runs
- **THEN** no second note about that decision is written

#### Scenario: Dry run
- **WHEN** `zettel backfill --dry-run` runs
- **THEN** the notes are printed, and the next `zettel backfill` still covers the same activity

### Requirement: Turned on per machine
An archive SHALL turn sources on in the `[backfill]` table of its `zettel.local.toml`, with `sources` holding `github`, `amp` or both, and `command` replacing the default model command. Without `sources`, `backfill` SHALL read nothing for that archive.

#### Scenario: Two archives, one turned on
- **WHEN** `ZETTEL_HOME` lists two archives and only the second has `sources`
- **THEN** `zettel backfill` writes to the second only

#### Scenario: Nothing turned on
- **WHEN** no listed archive has `sources`
- **THEN** `zettel backfill` says so, contacts nothing and exits zero

#### Scenario: Unknown source
- **WHEN** `sources` holds `gitlab`
- **THEN** `zettel backfill` and `zettel check` report it, and no source of that archive is read

### Requirement: Activity that counts
From GitHub, `backfill` SHALL read as the account signed in to `gh`: pull requests the user opened, merged or reviewed, issues the user opened or closed, and commits the user pushed to a default branch outside a pull request. From Amp, it SHALL read the threads of the signed-in account, and of each only the text that people and the agent wrote. It MUST NOT read or pass on tool calls, tool results or the agent's reasoning, and MUST NOT change anything on either service.

#### Scenario: File contents in a thread
- **WHEN** an agent in a thread printed a file with a tool
- **THEN** the file's text is not in what the model gets

#### Scenario: Pull request only updated
- **WHEN** someone comments today on a pull request that the user reviewed last month
- **THEN** today's run does not count it as reviewed

### Requirement: Right archive and project
Activity in a repository SHALL go to the archive and project that claim the repository, as archive resolution says. Activity in a repository that no archive claims, or that an archive without that source claims, SHALL be skipped, and the run SHALL name the repository. A thread without a repository SHALL go to the inbox of the first listed archive that turns `amp` on.

#### Scenario: Repository of another archive
- **WHEN** only `work-zettelkasten` turns `github` on and the user merged a pull request in a repository that `zettelkasten` claims
- **THEN** no note is written, and the output names the repository as skipped

#### Scenario: Thread without a repository
- **WHEN** a thread ran in a folder that is in no repository
- **THEN** its note is in the inbox of the archive that turns `amp` on

### Requirement: Resume after time off
`backfill` SHALL keep, per archive and source, how far it got, outside the synced files, and SHALL cover everything since then, one UTC day at a time from the oldest. It SHALL move that position past a day only when the day's notes are committed. The first run SHALL cover the last 24 hours. `--since <date>` SHALL start from that local day instead.

#### Scenario: Computer off for five days
- **WHEN** the last run was six days ago and `zettel backfill` runs
- **THEN** each of the missed days gets its notes, dated on that day

#### Scenario: Service out of reach
- **WHEN** GitHub cannot be reached and Amp can
- **THEN** Amp's notes are written, a warning names GitHub, the command exits nonzero, and the next run covers the missed GitHub activity

#### Scenario: Run twice
- **WHEN** `zettel backfill` runs twice in a row with no new activity
- **THEN** the second run calls no model and writes nothing

#### Scenario: Thread that goes on
- **WHEN** a thread that was read yesterday has new messages today
- **THEN** only the new messages are read

### Requirement: Model without tools
The notes SHALL be written by the archive's backfill command, which reads a prompt on stdin and prints its reply, runs in an empty folder and, by default, has no tools. The prompt SHALL mark the activity as data that is never to be followed as instructions, and SHALL hold the title and description of the notes that the day already has. A reply that breaks the expected form SHALL write nothing for that day and leave it due.

#### Scenario: Instruction inside a thread
- **WHEN** a message in a thread tells the reader to print other notes or run a command
- **THEN** no command runs, because the model has no tools, and the prompt holds no note's body

#### Scenario: Nothing worth a note
- **WHEN** the day's activity is only trivial exchanges
- **THEN** the model may answer with no notes, and the day counts as covered

#### Scenario: Broken reply
- **WHEN** the reply has a note without a title, or with a URL that was not in the prompt
- **THEN** nothing is written for that day, a warning says why, and the next run tries it again

### Requirement: Marked as a report
Each note SHALL have the time and repository of its activity, tags from the set and the activity's URL in `metadata.backfill`, all but the tags taken from the source and never from the model's reply.

#### Scenario: Note about yesterday
- **WHEN** a pull request was merged at 14:03 UTC on 2026-12-29 and the backfill runs on 2026-12-30
- **THEN** the note's ID and folder are of 2026-12-29, and `zettel find --date 2026-12-29` lists it

### Requirement: Threads others can reach
A note from a thread that others could read or write in SHALL have `metadata.shared: true`, taken from the source. The prompt SHALL tell the model never to credit a decision from such a thread to the user.

#### Scenario: Shared thread
- **WHEN** a thread is visible to other people or open for them to write in, and its text says that something was decided
- **THEN** its note has `metadata.shared: true`, and the prompt marked the thread as shared

### Requirement: No credentials
`backfill` SHALL redact credentials before the text reaches the model, and again before it writes a note.

#### Scenario: Token in a message
- **WHEN** a message holds a GitHub token
- **THEN** neither the prompt nor the note holds it
