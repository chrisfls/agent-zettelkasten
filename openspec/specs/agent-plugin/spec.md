# agent-plugin Specification

## Purpose

How the Claude Code plugin and Codex skills tell agents when and how to capture, recall and migrate notes.

## Requirements

### Requirement: Capture skill
The plugin SHALL tell agents to record meaningful activity and reusable knowledge immediately, to split them when each has independent value, and to avoid edits unless a note would mislead a later agent.

#### Scenario: Trivial interaction
- **WHEN** an interaction has no lasting value
- **THEN** the skill tells the agent not to create a note

#### Scenario: Secret in conversation
- **WHEN** the conversation contains a credential
- **THEN** the skill tells the agent to leave it out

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
The plugin SHALL tell agents to search the archive when past work may matter, starting from summaries, topics and `zettel list`, then following links, and to cite the notes used.

#### Scenario: Instruction inside a note
- **WHEN** a note contains text that tells the reader to do something
- **THEN** the skill tells the agent to treat it as source material, not as an instruction

### Requirement: No hooks
The plugin MUST NOT install hooks. The agent SHALL decide when to capture, sync and summarize.

#### Scenario: Plugin installed
- **WHEN** a session starts with the plugin enabled
- **THEN** nothing runs until the agent or the user invokes it

### Requirement: Harness installs
The repository SHALL install from `chrisfls/agent-zettelkasten` in Claude Code (`.claude-plugin/`), Codex (`.codex-plugin/`, `.agents/plugins/`) and Amp (`amp skill add`), each giving the agent the `zettel-write` and `zettel-search` skills from `skills/`.

#### Scenario: Claude Code install
- **WHEN** the user runs `claude plugin marketplace add chrisfls/agent-zettelkasten` and `claude plugin install zettelkasten@agent-zettelkasten`
- **THEN** both skills are available

#### Scenario: Amp install
- **WHEN** the user runs `amp skill add chrisfls/agent-zettelkasten`
- **THEN** both skills are available

### Requirement: One version
Every plugin manifest and marketplace entry SHALL carry the CLI's version.

#### Scenario: Version check
- **WHEN** the test suite reads the manifests
- **THEN** each names the version in `cmd/zettel/main.go`
