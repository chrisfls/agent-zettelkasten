## MODIFIED Requirements

### Requirement: Note format
A note SHALL be `zettels/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>/<id>.md` in a scope, its ID its UTC time to the millisecond as `yyyymmddThhmmssSSSZ`, and SHALL start with YAML front matter whose keys are `title`, `description`, `tags`, `repo` and `metadata`, in that order, then Obsidian's `aliases` and `cssclasses` and the `keys` listed in `zettel.toml`, kept as written, then a blank line and the body. `sync` SHALL warn and `check` SHALL report any other top-level key, and the CLI MUST NOT move it.

#### Scenario: Old header form
- **WHEN** a changed note starts with `summary: <text>` and a `---` line and its body ends with `#decision #checkpoint #correction`
- **THEN** `zettel sync` replaces the header with front matter holding that text as `description` and `tags: [decision, progress]`, leaves the body unchanged and warns that it has no `title`

#### Scenario: Editor key kept
- **WHEN** a changed note has a top-level `aliases: [ssh fix]`
- **THEN** `zettel sync` keeps it after `metadata` and reports nothing

#### Scenario: Key allowed by the user
- **WHEN** `zettel.toml` has `keys = ["publish"]` and a note has `publish: true`
- **THEN** nothing is reported

#### Scenario: Unknown key
- **WHEN** a changed zettel has a top-level `status: draft`
- **THEN** `zettel sync` commits the file with the key in place and warns, and `zettel check` reports it

#### Scenario: Topic front matter
- **WHEN** a topic has a top-level `status: draft`
- **THEN** nothing is reported, because topics belong to the user

### Requirement: Note creation
`zettel new` SHALL read a UTF-8 Markdown body from stdin, or from `--file <path>`, write a note in the resolved scope under an ID unused in every scope, print its absolute path, the scope and why it was chosen, and sync. It SHALL fail only for a missing, empty or multi-line title or description, an empty body, a missing `--tag` or one outside the tag set, a `--meta` without `=` or whose value is not one line of YAML, or a `--project` naming no scope. Lint findings MUST NOT fail it.

#### Scenario: Note written
- **WHEN** an agent runs the command with a one-line title, description and tag, and a body
- **THEN** the file holds front matter with them, then the body, and the command prints its path and its scope with the matching entry or path

#### Scenario: Simultaneous writers
- **WHEN** two agents on one machine pick the same timestamp
- **THEN** the second uses the next free millisecond and both notes exist

#### Scenario: Evening in a timezone behind UTC
- **WHEN** a note is created at 22:00 on December 3 at UTC-3
- **THEN** it is stored under `2026/2026-12/2026-12-04`

### Requirement: Local-time queries
`zettel find` SHALL read `--date` as a local day, month or year, or an inclusive range of them with either end open, and match every date without it. It SHALL print the archive folder once, then each matching zettel's path from the archive root, local time and title, with its description below, from the resolved scope, or from every scope with `--all` or, saying so, when the directory resolves to no project.

#### Scenario: Open range
- **WHEN** an agent runs `zettel find --date 2026-11..`
- **THEN** every note from November 1, local time, onwards is listed

#### Scenario: Local day spans two UTC days
- **WHEN** a user at UTC-3 runs `zettel find --date 2026-12-03`
- **THEN** the result includes the note stored under `2026/2026-12/2026-12-04` at 01:00 UTC and excludes notes before 03:00 UTC on December 3

#### Scenario: Outside any project
- **WHEN** an agent runs `zettel find` in a folder that is in no repository or project
- **THEN** every scope is searched and the output says so

### Requirement: Portable links
Links the CLI writes SHALL be a bare name when it is unique in the archive, otherwise the full path from the archive root without a leading `/` or `.md`, which Obsidian and Foam resolve alike. The CLI MUST NOT change the target of a link in a body.

#### Scenario: Month lists its days by path
- **WHEN** `zettel summarize` writes the `desktop/2026-12` summary and `2026-12-03` also has an `inbox` summary
- **THEN** the summary links that day as `[[desktop/summaries/daily/2026/2026-12/2026-12-03]]`

### Requirement: Link titles
`zettel sync`, which `new` and `summarize` run, SHALL set the text of every wikilink to a zettel, in any note, summary or topic, to its `title`, as `[[<target>|<title>]]`, adding ` > <heading>` for a heading link. It SHALL replace other text, drop `[`, `]`, `|` and backticks from the title, write `\|` in table cells, and leave alone embeds, links within a note, links to other files or missing IDs, and links to zettels without a title. `zettel check` MUST NOT report link text.

#### Scenario: Agent links by ID
- **WHEN** an agent runs `zettel new` with a body linking `[[20261203T155100123Z]]`
- **THEN** the committed note links `[[20261203T155100123Z|picom blur hides Steam's popup menus]]`

#### Scenario: Title changed
- **WHEN** the title of `20261203T155100123Z` is edited by hand and `zettel sync` runs
- **THEN** every note, summary and topic linking to it shows the new title, and the summaries of the changed notes are due

#### Scenario: Other text replaced
- **WHEN** a note links `[[20261203T155100123Z|this fix]]`
- **THEN** `zettel sync` replaces `this fix` with the title

#### Scenario: Heading link
- **WHEN** a note links `[[20261203T155100123Z#Cause]]`
- **THEN** `zettel sync` writes `[[20261203T155100123Z#Cause|picom blur hides Steam's popup menus > Cause]]`

#### Scenario: Block link
- **WHEN** a note links `[[20261203T155100123Z#^fix]]`
- **THEN** `zettel sync` writes `[[20261203T155100123Z#^fix|picom blur hides Steam's popup menus]]`

#### Scenario: Link in a table
- **WHEN** a table cell holds `[[20261203T155100123Z]]`
- **THEN** `zettel sync` writes `[[20261203T155100123Z\|picom blur hides Steam's popup menus]]`, so the cell stays whole

#### Scenario: Links left alone
- **WHEN** a note has `![[20261203T155100123Z]]`, `[[#Cause]]`, `[[desktop/topics/reporting]]`, `[[desktop/summaries/daily/2026/2026-12/2026-12-03]]` and a link to an ID that no note has
- **THEN** `zettel sync` leaves all five unchanged
