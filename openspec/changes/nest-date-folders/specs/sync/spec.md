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
- **WHEN** `desktop/summaries/daily/2026/2026-12/2026-12-03.md` conflicts
- **THEN** the upstream side is kept and the sync continues
