## MODIFIED Requirements

### Requirement: Project folders
Each top-level archive folder whose name does not start with `.` SHALL be a scope with `zettels/`, `summaries/` and `topics/`. `inbox` SHALL be the scope for notes in no project yet; every other folder SHALL be a project named by its folder. A name MUST match `[a-z0-9][a-z0-9._-]*` and MUST NOT be `zettels`, `summaries` or `topics`. The archive root SHALL hold no notes, summaries or topics.

#### Scenario: Note in a project
- **WHEN** an agent creates a note while the current directory resolves to project `desktop`
- **THEN** the note is written under `desktop/zettels/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>/`

#### Scenario: Project renamed
- **WHEN** the user renames a project folder and syncs
- **THEN** its notes, summaries and ID links keep working under the new name
