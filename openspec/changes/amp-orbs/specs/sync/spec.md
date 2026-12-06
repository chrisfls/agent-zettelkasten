## MODIFIED Requirements

### Requirement: Implicit Git setup
Before committing, the CLI SHALL create the archive folder, run `git init -b master` when it is not a repository, and add missing lines to `.gitattributes` (LF line endings, `merge=union` for `*/zettels/**`, `*/topics/**` and `*/project.toml`) and `.gitignore` (`*/project.local.toml`). It SHALL print once that it created an archive. When `ZETTEL_REMOTE_URL` is set, it SHALL clone instead, as "Clone on first use" says.

#### Scenario: First note on a new machine
- **WHEN** `zettel new` runs, the archive folder does not exist and `ZETTEL_REMOTE_URL` is unset
- **THEN** the folder and repository are created, the note is committed, the creation message is printed and the command exits zero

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

### Requirement: Sync on every write
Every command that changes the archive SHALL commit, merge the remote branch and push, retrying when another machine pushes first, and MUST NOT commit `project.local.toml` files.

#### Scenario: Remote moved
- **WHEN** the push is rejected because the remote has new commits
- **THEN** the CLI fetches, merges and pushes again, up to a fixed limit

#### Scenario: Offline
- **WHEN** the remote cannot be reached and `ZETTEL_REQUIRE_PUSH` is not `1`
- **THEN** `new` keeps the note committed locally, warns and exits zero, and a later sync pushes it

## ADDED Requirements

### Requirement: Clone on first use
When the archive folder is missing or empty and `ZETTEL_REMOTE_URL` is set, the CLI SHALL clone that remote into it with `origin` set to the remote, use `master` when the remote has no commits, and print once that it cloned the remote. When the clone fails, it SHALL exit nonzero and leave no archive.

#### Scenario: First command with a remote
- **WHEN** `ZETTEL_HOME` names a folder that does not exist, `ZETTEL_REMOTE_URL` names a repository with notes, and `zettel where` runs
- **THEN** the remote is cloned into `ZETTEL_HOME` with `origin` set to it, and `where` lists the projects from the remote

#### Scenario: Empty remote
- **WHEN** `ZETTEL_REMOTE_URL` names a repository with no commits and `zettel new` runs on a machine with no archive
- **THEN** the clone's branch is `master`, the note is committed and pushed to the remote

#### Scenario: Remote unreachable on first use
- **WHEN** `ZETTEL_REMOTE_URL` is set, the archive folder does not exist and the clone fails
- **THEN** the command exits nonzero with the reason, writes no note and leaves no archive folder
