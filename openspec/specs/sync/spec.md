# sync Specification

## Purpose

How the archive is committed, merged and pushed safely from several agents and machines.

## Requirements

### Requirement: Sync on every write
Every command that changes the archive SHALL commit, merge the remote branch and push, retrying when another machine pushes first, and MUST NOT commit `project.local.toml` files.

#### Scenario: Remote moved
- **WHEN** the push is rejected because the remote has new commits
- **THEN** the CLI fetches, merges and pushes again, up to a fixed limit

#### Scenario: Offline
- **WHEN** the remote cannot be reached and `ZETTEL_REQUIRE_PUSH` is not `1`
- **THEN** `new` keeps the note committed locally, warns and exits zero, and a later sync pushes it

### Requirement: One Git writer per machine
The CLI SHALL hold a lock during Git operations and SHALL recover a lock whose process is gone. It MUST NOT hold that lock while waiting for a model.

#### Scenario: Two agents capture together
- **WHEN** two agents create notes at the same time
- **THEN** both notes are committed without an index lock error

### Requirement: Conflict handling
The CLI SHALL keep both sides of note, topic and `project.toml` conflicts, take the upstream side of summary conflicts in every scope, and otherwise abort the merge, keep local commits and warn with the conflicting files.

#### Scenario: Topic conflict
- **WHEN** a topic file conflicts
- **THEN** both sides are kept and the sync continues

#### Scenario: Settings conflict
- **WHEN** `zettel.toml` conflicts
- **THEN** the merge is aborted, local commits remain and the file is reported

#### Scenario: Project summary conflict
- **WHEN** `desktop/summaries/daily/2026/2026-12/desktop-2026-12-03.md` conflicts
- **THEN** the upstream side is kept and the sync continues

#### Scenario: Summary renamed on both machines
- **WHEN** two machines each renamed `desktop/summaries/daily/2026/2026-12/2026-12-03.md` to `desktop-2026-12-03.md` and the second one syncs
- **THEN** the merge keeps one `desktop-2026-12-03.md` and the sync continues

### Requirement: Implicit Git setup
Before committing, the CLI SHALL create the default archive's folder, run `git init -b master` when it is not a repository, and add missing lines to `.gitattributes` (LF line endings, `merge=union` for `*/zettels/**`, `*/topics/**` and `*/project.toml`) and `.gitignore` (`*/project.local.toml`) of the archive it writes. It SHALL print once that it created an archive. With `ZETTEL_REMOTE_URL` set, it SHALL clone instead, as "Clone on first use" says. It MUST NOT create any other listed archive.

#### Scenario: First note on a new machine
- **WHEN** `zettel new` runs, the archive folder does not exist and `ZETTEL_REMOTE_URL` is unset
- **THEN** the folder and repository are created, the note is committed, the creation message is printed and the command exits zero

#### Scenario: Second archive missing
- **WHEN** `ZETTEL_HOME` lists two folders, the second does not exist, and `zettel new` resolves to it
- **THEN** no folder is created, as "Missing archives" says

### Requirement: Never block
The CLI SHALL save notes and exit zero when the archive has no remote, the remote is unreachable, a merge stops on a conflict or no single project matches, and SHALL warn in each case except a missing remote. When `ZETTEL_REQUIRE_PUSH` is `1`, a command that changed the archive SHALL instead exit nonzero, after its local commit and normal output, when the archive has no `origin` or its changes did not reach `origin`.

#### Scenario: No remote
- **WHEN** the archive repository has no remote and a note is created
- **THEN** it is committed and nothing is printed about pushing

#### Scenario: Push required and remote refuses
- **WHEN** `ZETTEL_REQUIRE_PUSH=1`, `origin` refuses the push and `zettel new` runs
- **THEN** the note's path is printed on stdout, the note stays committed locally, the reason is printed on stderr and the command exits nonzero

#### Scenario: Push required and no remote
- **WHEN** `ZETTEL_REQUIRE_PUSH=1`, the archive has no `origin` and `zettel sync` runs
- **THEN** local changes are committed and the command exits nonzero, saying that the archive has no `origin`

#### Scenario: Push required and pushed
- **WHEN** `ZETTEL_REQUIRE_PUSH=1` and `zettel new` pushes the note to `origin`
- **THEN** the command exits zero

#### Scenario: Push required and only reading
- **WHEN** `ZETTEL_REQUIRE_PUSH=1`, the remote is unreachable and `zettel find` runs
- **THEN** it warns, lists notes from the local copy and exits zero

### Requirement: Tidy changed notes
`zettel sync` SHALL tidy only the strict parts of notes and summaries changed since the last commit: front matter order and value forms, LF endings, one final newline and credential redaction. It MUST NOT otherwise change `metadata`, other keys or bodies, except link titles. It SHALL warn about missing titles, descriptions or front matter tags, values outside the tag set, long titles or descriptions, unknown top-level keys, lint findings, and names or folders that are not UTC IDs.

#### Scenario: Hand-written note
- **WHEN** an agent writes a note with CRLF endings, a line ending in two spaces and `tags` as a block list, and runs `zettel sync`
- **THEN** the committed file has LF endings, `tags` on one line and both trailing spaces kept

### Requirement: Reads see other machines
`zettel find` and `zettel where` SHALL sync before reading, fetching only when the last fetch, judged by `.git/FETCH_HEAD`, is over a minute old, and SHALL warn and use the local copy when that fails. Commands that write SHALL always fetch.

#### Scenario: Note from another machine
- **WHEN** a note was pushed from another machine over a minute after the last fetch and an agent runs `zettel find`
- **THEN** the note is listed

#### Scenario: Searches in a row
- **WHEN** an agent runs `zettel find` five times within a minute
- **THEN** only the first contacts the remote

### Requirement: Merged changes
When a merge brings changes, `zettel sync` SHALL tidy the files it brought, set link titles and file inbox notes as it does for local changes, and commit the result before pushing. A strict key written twice, as a union merge can leave it, SHALL keep its last value, with `tags` combined, and `sync` SHALL warn.

#### Scenario: Title changed on another machine
- **WHEN** another machine pushed a new title for `20261203T155100123Z` and a note on this machine links to it
- **THEN** `zettel sync` merges, updates the link's text, commits and pushes both together

#### Scenario: Strict key left twice
- **WHEN** a union merge leaves a note with two `description:` lines
- **THEN** `zettel sync` keeps the second, writes one and warns

### Requirement: Clone on first use
When the default archive's folder is missing or empty and `ZETTEL_REMOTE_URL` is set, the CLI SHALL clone that remote into it with `origin` set to the remote, use `master` when the remote has no commits, and print once that it cloned the remote. When the clone fails, it SHALL exit nonzero and leave no archive.

#### Scenario: First command with a remote
- **WHEN** `ZETTEL_HOME` names a folder that does not exist, `ZETTEL_REMOTE_URL` names a repository with notes, and `zettel where` runs
- **THEN** the remote is cloned into `ZETTEL_HOME` with `origin` set to it, and `where` lists the projects from the remote

#### Scenario: Empty remote
- **WHEN** `ZETTEL_REMOTE_URL` names a repository with no commits and `zettel new` runs on a machine with no archive
- **THEN** the clone's branch is `master`, the note is committed and pushed to the remote

#### Scenario: Remote unreachable on first use
- **WHEN** `ZETTEL_REMOTE_URL` is set, the archive folder does not exist and the clone fails
- **THEN** the command exits nonzero with the reason, writes no note and leaves no archive folder

#### Scenario: Remote with two archives
- **WHEN** `ZETTEL_HOME` lists two folders that do not exist and `ZETTEL_REMOTE_URL` is set
- **THEN** only the first folder is cloned from that remote
