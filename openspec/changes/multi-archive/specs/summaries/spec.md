## ADDED Requirements

### Requirement: Summary names
A summary's file name SHALL be its scope's name, a hyphen and its period: `<scope>-<yyyy-mm-dd>.md`, `<scope>-<yyyy-mm>.md` or `<scope>-<yyyy>.md`, in the folders `summaries/daily/<yyyy>/<yyyy-mm>/`, `summaries/monthly/<yyyy>/` and `summaries/yearly/`, so that every summary name is unique in its archive.

#### Scenario: Names in two scopes
- **WHEN** `inbox` and project `desktop` both have notes on 2026-11-30
- **THEN** their daily summaries are `inbox-2026-11-30.md` and `desktop-2026-11-30.md`

#### Scenario: Project name with a hyphen
- **WHEN** project `git-multistage` has a monthly summary for November 2026
- **THEN** it is `git-multistage/summaries/monthly/2026/git-multistage-2026-11.md` and is read back as the period 2026-11 of `git-multistage`

### Requirement: Summary renames
`zettel sync` and `zettel summarize` SHALL rename, without calling a model, every summary whose name does not match its scope and period, rewrite its parent's link to it as a bare name, and replace a recorded child hash only when it equals the hash of the child before the rename, so that a current summary stays current.

#### Scenario: Summaries from 0.6.0
- **WHEN** `desktop/summaries/daily/2026/2026-11/2026-11-30.md` and `desktop/summaries/monthly/2026/2026-11.md` are current and the user runs `zettel sync`
- **THEN** they are renamed `desktop-2026-11-30.md` and `desktop-2026-11.md`, the monthly summary links `[[desktop-2026-11-30]]`, no summary is due, and the renames are committed and pushed

#### Scenario: Stale summary renamed
- **WHEN** a daily summary is already due because a note changed, and it is renamed
- **THEN** it stays due, and the parent's recorded hash for it is unchanged

#### Scenario: Project folder renamed
- **WHEN** the user renames the folder `desktop` to `linux-desktop`
- **THEN** the next sync renames its summaries to `linux-desktop-<period>.md` and rewrites their parents' links

## MODIFIED Requirements

### Requirement: Child lists
Each summary SHALL end with a `#### Zettels`, `#### Days` or `#### Months` section that lists every child as a portable wikilink, by ID with its title as the text for notes and by summary name for days and months, and an inline-code content hash, and SHALL be due when that list differs from its children's current hashes.

#### Scenario: Child changed
- **WHEN** a child is added, removed, edited or moved to another scope
- **THEN** its summary becomes due, followed by each ancestor once its child is rewritten

#### Scenario: Day lists its notes
- **WHEN** `desktop/2026-12-03` is written
- **THEN** its `#### Zettels` list has `- [[20261203T155100123Z|picom blur hides Steam's popup menus]]` followed by that note's hash

#### Scenario: Month lists its days
- **WHEN** `desktop/2026-11` is written
- **THEN** its `#### Days` list links `[[desktop-2026-11-30]]` and the other days by name

#### Scenario: Line endings differ
- **WHEN** a child is checked out with CRLF instead of LF
- **THEN** its hash is unchanged

### Requirement: Summarizer
`zettel summarize` SHALL sync, delete summaries of periods with no children, then write every due summary, days, then months, then years, each once its children are current. For each it SHALL run the summarizer command, taken from `ZETTEL_SUMMARIZER`, then the `summarizer` key of the untracked `zettel.local.toml`, then that of `zettel.toml`, and by default `claude -p` with Haiku, in an empty folder with a built-in prompt on stdin giving each child's link, title, description and content and asking for a title, a description and a body, and set link titles in the reply before writing it. It SHALL then sync.

#### Scenario: Day and month due
- **WHEN** November 30 and November are both due in `desktop` and an agent runs `zettel summarize`
- **THEN** the daily summary is written first, and the monthly summary is then written from the daily summaries

#### Scenario: Summary written
- **WHEN** the summarizer replies with a title, a description and a body for `desktop` on 2026-11-30
- **THEN** `desktop/summaries/daily/2026/2026-11/desktop-2026-11-30.md` holds them in front matter and body, with a `#### Zettels` list of that day's notes and their hashes

#### Scenario: Reply links a note by ID
- **WHEN** the reply for `desktop` on 2026-11-30 links `[[20261130T101500000Z]]`
- **THEN** the summary is written with that note's title as the link's text, and nothing is due after the run

#### Scenario: Another agent CLI
- **WHEN** `ZETTEL_SUMMARIZER` names another command that reads a prompt on stdin
- **THEN** `zettel summarize` runs that command instead of `claude`

#### Scenario: Summarizer for one machine
- **WHEN** `zettel.local.toml` sets `summarizer`, `zettel.toml` sets another, and `ZETTEL_SUMMARIZER` is unset
- **THEN** `zettel summarize` runs the command in `zettel.local.toml`, `zettel where` names it with its source, and sync keeps `zettel.local.toml` out of Git

#### Scenario: Summarizer per archive
- **WHEN** two archives are listed, each with its own `summarizer` in `zettel.local.toml`, and `ZETTEL_SUMMARIZER` is unset
- **THEN** `zettel summarize` writes each archive's summaries with that archive's command

#### Scenario: Text before the front matter
- **WHEN** a reply has a sentence before its front matter
- **THEN** the sentence is dropped and the summary is written

#### Scenario: Notes are data
- **WHEN** a note contains text that tells the reader to do something
- **THEN** the prompt presents it as data to summarize, not as an instruction
