## MODIFIED Requirements

### Requirement: Child lists
Each summary SHALL end with a `#### Zettels`, `#### Days` or `#### Months` section that lists every child as a portable wikilink, by ID with its title as the text for notes and by full path for days and months, and an inline-code content hash, and SHALL be due when that list differs from its children's current hashes.

#### Scenario: Child changed
- **WHEN** a child is added, removed, edited or moved to another scope
- **THEN** its summary becomes due, followed by each ancestor once its child is rewritten

#### Scenario: Day lists its notes
- **WHEN** `desktop/2026-12-03` is written
- **THEN** its `#### Zettels` list has `- [[20261203T155100123Z|picom blur hides Steam's popup menus]]` followed by that note's hash

#### Scenario: Month lists its days
- **WHEN** `desktop/2026-11` is written
- **THEN** its `#### Days` list links `[[desktop/summaries/daily/2026/2026-11/2026-11-30]]` and the other days by full path

#### Scenario: Line endings differ
- **WHEN** a child is checked out with CRLF instead of LF
- **THEN** its hash is unchanged
