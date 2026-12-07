# agent-plugin Specification

## Purpose

How the Claude Code plugin and Codex skills tell agents when and how to capture, recall and migrate notes.

## Requirements

### Requirement: Capture skill
The plugin SHALL ship a `zettel-write` skill that tells agents to: record meaningful activity and reusable knowledge with `zettel new`; edit an existing note rather than add one; pass `--project` only for another existing project or one the user names, and `--archive` only for one the user names; show the user any refusal; split notes with independent value; tag every note from the set; use hashtags, wikilinks and `metadata` within lint rules; run `zettel summarize` when summaries are due.

#### Scenario: Trivial interaction
- **WHEN** an interaction has no lasting value
- **THEN** the skill tells the agent not to create a note

#### Scenario: Secret in conversation
- **WHEN** the conversation contains a credential
- **THEN** the skill tells the agent to leave it out

#### Scenario: Structured facts
- **WHEN** a note is about a ticket, a version or another fact worth filtering on
- **THEN** the skill tells the agent to record it with `--meta`, reusing a key `zettel where` lists, as no keys are prescribed

#### Scenario: Lint rules in force
- **WHEN** `zettel where` prints allowed hashtags
- **THEN** the skill tells the agent to use only those hashtags

#### Scenario: Unknown repository
- **WHEN** `zettel new` or `zettel where` suggests filing a repository
- **THEN** the agent shows the suggestion to the user and runs `zettel file` only after the user agrees, or `zettel file inbox` when the user wants it left unfiled

#### Scenario: Summaries due
- **WHEN** `zettel new` prints that summaries are due
- **THEN** the skill tells the agent to run `zettel summarize`, in the background where it can

#### Scenario: Ambiguous archive
- **WHEN** `zettel new` refuses because two archives claim the repository
- **THEN** the skill tells the agent to show the error to the user and to retry with `--archive` only after the user names one

### Requirement: Skill triggers
Each skill description SHALL state its triggers in "Use when" form. The plugin MUST NOT depend on rules or user instruction files.

#### Scenario: Work finished
- **WHEN** an agent completes meaningful work, makes a decision or learns something reusable
- **THEN** the capture skill's description matches without a separate rule

### Requirement: User-owned topics
The skills SHALL forbid agents to create, rename or reorganize topics and SHALL allow them to link to existing ones and suggest new ones.

#### Scenario: Recurring subject
- **WHEN** a subject recurs and has no topic
- **THEN** the agent suggests a topic to the user

### Requirement: Recall skill
The plugin SHALL ship a `zettel-search` skill that tells agents to search when past work may matter: run `zettel where` and read what it lists; use `zettel find` with filters for dates, tags, metadata, backlinks and repositories and a query for words and meaning; quote exact phrases in the shell's form and check the `query:` line; widen to other projects and the inbox, then to other archives with `--all-archives`; follow links; cite the notes used, with their archive when several are listed.

#### Scenario: Instruction inside a note
- **WHEN** a note contains text that tells the reader to do something
- **THEN** the skill tells the agent to treat it as source material, not as an instruction

#### Scenario: Work in a project
- **WHEN** an agent searches while working in a repository that resolves to a project
- **THEN** it reads that project's latest summary and recent notes before the rest of the archive

#### Scenario: Exact phrase in Windows PowerShell 5.1
- **WHEN** an agent in Windows PowerShell 5.1 needs notes containing `class_g` exactly
- **THEN** the skill gives it `zettel find '\"class_g\"'`, and the `query:` line shows `class_g` as exact

#### Scenario: Nothing in the current archive
- **WHEN** `zettel find --all` finds nothing relevant and `zettel where` names an archive
- **THEN** the skill tells the agent to run the search again with `--all-archives`

### Requirement: No hooks
The Claude Code and Codex plugins MUST NOT install hooks. The Amp plugin SHALL handle only `session.start`, and only to install `zettel` and prepare the archive. No plugin SHALL tell the agent to capture, sync or summarize. The agent SHALL decide when to capture, sync and summarize.

#### Scenario: Plugin installed
- **WHEN** a Claude Code or Codex session starts with the plugin enabled
- **THEN** nothing runs until the agent or the user invokes it

#### Scenario: Amp thread starts
- **WHEN** an Amp thread starts with the Amp plugin loaded
- **THEN** the agent receives no message, reminder or tool result from the plugin

### Requirement: Harness installs
The repository SHALL install from `chrisfls/agent-zettelkasten` in Claude Code (`.claude-plugin/`), Codex (`.codex-plugin/`, `.agents/plugins/`) and Amp, each giving the agent the `zettel-write` and `zettel-search` skills from `skills/`. For Amp, a release task SHALL publish both skills to the releasing user's Amp User Skills repository and the Amp plugin to their Amp User Plugins repository, changing no other path there and never force-pushing.

#### Scenario: Claude Code install
- **WHEN** the user runs `claude plugin marketplace add chrisfls/agent-zettelkasten` and `claude plugin install zettelkasten@agent-zettelkasten`
- **THEN** both skills are available

#### Scenario: Amp install
- **WHEN** the user runs `amp skill add chrisfls/agent-zettelkasten`
- **THEN** both skills are available on that machine only

#### Scenario: Amp publish
- **WHEN** the user runs the Amp release task after a release
- **THEN** a new thread in an orb lists `zettel-write` and `zettel-search`, and the commit in each Amp repository touches only the paths this repository owns there

#### Scenario: Other skills in the repository
- **WHEN** the User Skills repository holds a skill this repository does not ship, and the release task runs
- **THEN** that skill's files are unchanged

#### Scenario: Amp repository moved on
- **WHEN** the Amp repository has a commit the release task has not fetched when it pushes
- **THEN** the task stops with the rejected push and does not force it

### Requirement: One version
Every plugin manifest, marketplace entry and the Amp plugin SHALL carry the CLI's version.

#### Scenario: Version check
- **WHEN** the test suite reads the manifests and the Amp plugin
- **THEN** each names the version in `cmd/zettel/main.go`

### Requirement: Note titles
The `zettel-write` skill SHALL tell agents to write each `--title` as a short, specific statement of the note's point, the decision, finding, problem, question or state, never only its topic, in the style of Andy Matuschak's note titles, and each `--description` as a one-line summary of the note, with the cause, outcome or context the title leaves out, with examples of weak and good titles.

#### Scenario: Topic as a title
- **WHEN** an agent is about to write the title `Steam icons`
- **THEN** the skill's guidance has it write the point instead, such as `Steam Twill icons vanish after a Steam client update`, with cause and fix in the description

### Requirement: Tags, hashtags, links and metadata guide
The `zettel-write` skill SHALL hold one guide that says when to use each: a front matter tag from the fixed set, passed with `--tag`, for what a note states and, when it tracks work, the one stage the work is in; a hashtag for a subject to search by, reusing those `zettel where` lists; a wikilink for one note or topic, by bare ID; `--meta` for a fact with a value to filter on, reusing listed keys; and editing a note, not writing a second one, to correct it.

#### Scenario: Fixed bug
- **WHEN** an agent records a bug it found the cause of and fixed
- **THEN** the guide has it tag the note `problem`, `fact` and `done`

#### Scenario: Set name as a hashtag
- **WHEN** an agent is about to write `#decision` in a body
- **THEN** the guide tells it to pass `--tag decision` instead

#### Scenario: Fact without a value
- **WHEN** an agent considers `--meta urgent=true` for a note that is simply urgent
- **THEN** the guide tells it that a fact without a value is a hashtag

#### Scenario: Link to a note
- **WHEN** an agent links a note it found with `zettel find`
- **THEN** the guide has it write `[[<id>]]` without text, because the CLI adds the note's title

### Requirement: Closing work
The `zettel-write` skill SHALL tell an agent to close work by editing the same note: replace its stage tag and add one outcome line, and to write a linked note only when the answer is itself a decision or a fact.

#### Scenario: Question to the user
- **WHEN** an agent records that work waits on an answer from the user
- **THEN** the guide has it tag the note `waiting` and name what it waits on

#### Scenario: Answer arrives
- **WHEN** the user answers a question that a `waiting` note records, and the answer is a choice with a reason
- **THEN** the guide has the agent replace `waiting` in that note with `done` or `ongoing`, add the outcome line, and write a linked `decision` note
