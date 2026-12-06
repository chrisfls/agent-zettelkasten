## MODIFIED Requirements

### Requirement: Tags, hashtags, links and metadata guide
The `zettel-write` skill SHALL hold one guide that says when to use each: a front matter tag, required, from the fixed set and passed with `--tag`, with each value's meaning, in two families, the kind of statement a note makes and, when the note tracks work, the one stage the work is in; a hashtag for a subject to search by, reusing the hashtags `zettel where` lists; a wikilink for one specific note or topic, linking notes by bare ID; `--meta` for a fact with a value to filter on, reusing listed keys; and editing a note, not writing a second one, to correct it. The guide SHALL tell an agent to close work by editing the same note: replace its stage tag and add one outcome line, and to write a linked note only when the answer is itself a decision or a fact.

#### Scenario: Fixed bug
- **WHEN** an agent records a bug it found the cause of and fixed
- **THEN** the guide has it tag the note `problem`, `fact` and `done`

#### Scenario: Question to the user
- **WHEN** an agent records that work waits on an answer from the user
- **THEN** the guide has it tag the note `waiting` and name what it waits on

#### Scenario: Answer arrives
- **WHEN** the user answers a question that a `waiting` note records, and the answer is a choice with a reason
- **THEN** the guide has the agent replace `waiting` in that note with `done` or `ongoing`, add the outcome line, and write a linked `decision` note

#### Scenario: Set name as a hashtag
- **WHEN** an agent is about to write `#decision` in a body
- **THEN** the guide tells it to pass `--tag decision` instead

#### Scenario: Fact without a value
- **WHEN** an agent considers `--meta urgent=true` for a note that is simply urgent
- **THEN** the guide tells it that a fact without a value is a hashtag

#### Scenario: Link to a note
- **WHEN** an agent links a note it found with `zettel find`
- **THEN** the guide has it write `[[<id>]]` without text, because the CLI adds the note's title
