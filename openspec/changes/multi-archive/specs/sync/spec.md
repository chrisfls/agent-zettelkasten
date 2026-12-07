## MODIFIED Requirements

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
Before committing, the CLI SHALL create the default archive's folder, run `git init -b master` when it is not a repository, and add missing lines to `.gitattributes` (LF line endings, `merge=union` for `*/zettels/**`, `*/topics/**` and `*/project.toml`) and `.gitignore` (`*/project.local.toml`) of the archive it writes. It SHALL print once that it created an archive. When `ZETTEL_REMOTE_URL` is set, it SHALL clone instead, as "Clone on first use" says. It MUST NOT create any other listed archive.

#### Scenario: First note on a new machine
- **WHEN** `zettel new` runs, the archive folder does not exist and `ZETTEL_REMOTE_URL` is unset
- **THEN** the folder and repository are created, the note is committed, the creation message is printed and the command exits zero

#### Scenario: Second archive missing
- **WHEN** `ZETTEL_HOME` lists two folders, the second does not exist, and `zettel new` resolves to it
- **THEN** no folder is created, as "Missing archives" says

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
