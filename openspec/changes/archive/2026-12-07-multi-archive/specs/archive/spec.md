## MODIFIED Requirements

### Requirement: Note creation
`zettel new` SHALL read a UTF-8 Markdown body from stdin or `--file <path>`, write a note in the resolved scope under an ID unused in its archive, print its absolute path, the scope and why, and sync that archive. It SHALL fail only for a missing, empty or multi-line title or description, an empty body, a missing or unknown `--tag`, a `--meta` without `=` or not one line of YAML, an unknown `--project` or `--archive`, or an ambiguous or missing archive. Lint findings MUST NOT fail it.

#### Scenario: Note written
- **WHEN** an agent runs the command with a one-line title, description and tag, and a body
- **THEN** the file holds front matter with them, then the body, and the command prints its path and its scope with the matching entry or path

#### Scenario: Simultaneous writers
- **WHEN** two agents on one machine pick the same timestamp
- **THEN** the second uses the next free millisecond and both notes exist

#### Scenario: Evening in a timezone behind UTC
- **WHEN** a note is created at 22:00 on December 3 at UTC-3
- **THEN** it is stored under `2026/2026-12/2026-12-04`

#### Scenario: Project in a named archive
- **WHEN** an agent runs `zettel new --archive timeline-zettelkasten --project core`
- **THEN** the note is written to `core` in `timeline-zettelkasten`, whatever the current folder

### Requirement: Locating notes
`zettel where` SHALL print the resolved archive's folder and, when more than one archive is listed, its name and why it was chosen; the resolved scope, its folder and why it was chosen; its repositories and local paths; its latest monthly summary; the path, title and description of its five latest notes; the tag set with its meanings; up to 30 of its most used hashtags and `metadata` keys; any lint rules; and, when resolution fell through to the inbox, the suggestions.

#### Scenario: Agent searches the archive
- **WHEN** an agent runs `zettel where` in a mapped repository
- **THEN** it gets the archive folder, the project's folder, its latest summary and recent notes, which it can read with ordinary tools

#### Scenario: Names already in use
- **WHEN** the project's notes use `#steam` 40 times and `#ssh` twice, and the `metadata` key `ticket` once
- **THEN** `where` lists `steam` before `ssh` and lists `ticket`, and suggests no other names

#### Scenario: Two archives
- **WHEN** two archives are listed and an agent runs `zettel where` in a clone of `github.com/timeline-holdings/core`
- **THEN** the first line names `timeline-zettelkasten`, its folder and the claim that matched, followed by the scope

### Requirement: Offline check
`zettel check` SHALL report, over every scope of every listed archive, without changing files or using the network: notes whose name, folder or front matter is wrong, including unknown keys, untagged zettels and values outside the tag set; lint findings; missing, stale or misnamed summaries; invalid or reserved folder names; invalid project config or `zettel.toml`; missing `.gitattributes` or `.gitignore` lines; and claims that overlap between archives. It SHALL exit nonzero when it finds any.

#### Scenario: Problem found
- **WHEN** a note has no description
- **THEN** the command names the file and exits nonzero

#### Scenario: Note in the wrong day
- **WHEN** a note's ID is 01:00 UTC on December 4 and it is in `2026/12/03/`
- **THEN** the command names the file

#### Scenario: Summary with an old name
- **WHEN** `desktop/summaries/monthly/2026/2026-11.md` has not been renamed yet
- **THEN** the command names the file and says the next sync renames it

### Requirement: Portable links
Links the CLI writes SHALL be a bare name when it is unique in the archive, otherwise the full path from the archive root without a leading `/` or `.md`, which Obsidian and Foam resolve alike. The CLI MUST NOT change the target of a link in a body.

#### Scenario: Month lists its days by name
- **WHEN** `zettel summarize` writes the `desktop/2026-12` summary and `2026-12-03` also has an `inbox` summary
- **THEN** the summary links that day as `[[desktop-2026-12-03]]`

#### Scenario: Month lists its days by path
- **WHEN** `zettel summarize` writes the `desktop/2026-12` summary and a hand-written `desktop/topics/desktop-2026-12-03.md` also exists
- **THEN** the summary links that day as `[[desktop/summaries/daily/2026/2026-12/desktop-2026-12-03]]`
