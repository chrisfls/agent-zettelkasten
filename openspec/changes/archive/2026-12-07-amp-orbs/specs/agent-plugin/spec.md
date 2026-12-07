## MODIFIED Requirements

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
