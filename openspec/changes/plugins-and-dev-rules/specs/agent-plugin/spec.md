## ADDED Requirements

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

## REMOVED Requirements

### Requirement: Generated plugin
**Reason**: The skills are tracked once in `skills/`; `.rulesync/` now holds contributor rules.
**Migration**: Edit `skills/<name>/SKILL.md` directly.
