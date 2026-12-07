# amp-plugin Specification

## Purpose

How the Amp plugin prepares an Amp orb so its agent can write and search the user's archive, with GitHub as the only copy that outlives the orb.

## Requirements

### Requirement: Orbs only
The Amp plugin SHALL act once per thread, on `session.start`, and only when it runs in an Amp orb. On the Amp CLI and on runners it SHALL do nothing.

#### Scenario: Thread on the Mac
- **WHEN** an Amp CLI thread starts on the Mac with the plugin loaded
- **THEN** the plugin runs no command, and `zettel` and its environment are what the login shell gives

#### Scenario: Thread in an orb
- **WHEN** a thread starts in an orb
- **THEN** the plugin prepares `zettel` and the archive before it returns from `session.start`

### Requirement: zettel at the plugin's version
In an orb, the plugin SHALL make a `zettel` command available on the agent shell's `PATH` that runs the release binary of the plugin's own version for the orb's OS and architecture, and SHALL check the binary against the release's `checksums.txt` before it installs it. It SHALL reuse a binary of that version that it installed earlier.

#### Scenario: Fresh orb
- **WHEN** a thread starts in an orb without `zettel` and the agent runs `zettel --version`
- **THEN** it prints the plugin's version

#### Scenario: Resumed orb
- **WHEN** a thread resumes in an orb where the plugin already installed this version
- **THEN** the plugin downloads nothing

#### Scenario: Checksum mismatch
- **WHEN** the downloaded archive does not match `checksums.txt`
- **THEN** the plugin installs nothing and reports the mismatch to the user

### Requirement: Archive settings in the agent's shell
In an orb, every `zettel` run from the agent's shell SHALL get `ZETTEL_HOME`, `ZETTEL_REMOTE_URL`, `ZETTEL_REQUIRE_PUSH=1` and `ZETTEL_SUMMARIZER`, without the agent setting them. A value already in the environment SHALL win over the plugin's.

#### Scenario: Agent runs zettel
- **WHEN** the agent in an orb runs `zettel where` in a new shell
- **THEN** `zettel` reads the archive in the plugin's `ZETTEL_HOME`, with push required

#### Scenario: Value set in Amp settings
- **WHEN** the user set `ZETTEL_HOME` as an Amp environment variable
- **THEN** `zettel` uses the user's value

### Requirement: Archive ready
In an orb, the plugin SHALL make sure the archive exists as a clone of `ZETTEL_REMOTE_URL`, add `origin` when the archive has none, and push local commits that are not on `origin`. When `origin` names another repository, it SHALL leave the archive unchanged and report it.

#### Scenario: Fresh orb
- **WHEN** a thread starts in an orb with no archive
- **THEN** the archive is cloned from `ZETTEL_REMOTE_URL` before the agent's first tool call

#### Scenario: Resumed orb with unpushed notes
- **WHEN** a thread resumes in an orb whose archive has commits that are not on `origin`
- **THEN** the plugin pushes them

#### Scenario: Different origin
- **WHEN** the archive's `origin` names another repository
- **THEN** the plugin changes nothing in the archive and reports the mismatch to the user

### Requirement: Summarizer in orbs
In an orb, the plugin's `ZETTEL_SUMMARIZER` SHALL be an Amp command that reads the prompt on stdin and prints the reply on stdout. The default summarizer elsewhere SHALL stay as it is.

#### Scenario: Summary due in an orb
- **WHEN** one summary is due and the agent in an orb runs `zettel summarize`
- **THEN** the summary is written, committed and pushed

### Requirement: Quiet and safe
The plugin SHALL report failures to the user and its log, never to the agent. It MUST NOT print or log a GitHub token, a credential or the contents of `~/.env`.

#### Scenario: Push fails at session start
- **WHEN** the plugin cannot push the archive at `session.start`
- **THEN** the user sees a notification with the reason, and the agent's context holds nothing from the plugin

#### Scenario: Git error with a credential
- **WHEN** a Git command fails and its output holds a URL with a credential
- **THEN** the plugin's report and log show the URL without the credential
