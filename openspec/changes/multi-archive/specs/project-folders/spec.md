## MODIFIED Requirements

### Requirement: Project resolution
The CLI SHALL first resolve the archive, then a scope inside that archive in this order: `--project`; inside the archive, the scope folder containing the current directory, else the inbox; inside a Git repository, over all its remotes and every scope's entries, the inbox's included, an entry whose branch matches, then an exact entry, then a pattern; a local path containing the repository's main location or the current directory, deepest first; else the inbox. Several scopes at one step SHALL resolve to the inbox with a warning.

#### Scenario: Branch entry beats repository entry
- **WHEN** project `desktop` lists `github.com/chrisfls/dotfiles@steam-*`, project `dotfiles` lists `github.com/chrisfls/dotfiles`, and the current branch is `steam-theme`
- **THEN** the note is written to `desktop`

#### Scenario: Nested folder projects
- **WHEN** one project's local path contains another's and the current directory is inside both
- **THEN** it resolves to the project with the deeper path

#### Scenario: Two projects claim a repository
- **WHEN** a repository's remote is an exact entry in two projects of one archive
- **THEN** the note is saved in that archive's inbox, the command exits zero and the warning names both projects

#### Scenario: Project in the archive the repository resolved to
- **WHEN** a clone of `github.com/timeline-holdings/core` resolves to `timeline-zettelkasten` and the default archive also has a project named `core`
- **THEN** the note is written to `core` in `timeline-zettelkasten`

### Requirement: Filing
`zettel file <scope> [<repo> | @<branch> | <path>]` SHALL map the source, by default the current repository or folder, to the scope of the resolved archive or of `--archive`: a remote goes to `project.toml` with the branch when the argument has one, `@<branch>` alone meaning the current repository, and a folder or remote-less repository goes to `project.local.toml` by its main location. It SHALL refuse, changing nothing, when another archive claims the source. It SHALL remove an identical entry from other scopes, move matching inbox notes into the scope, print the changes and sync.

#### Scenario: Repository filed
- **WHEN** the user runs `zettel file desktop` in a clone of `github.com/chrisfls/steam-icons` with three inbox notes from it
- **THEN** `desktop/project.toml` lists `github.com/chrisfls/steam-icons` and the three notes are in `desktop/zettels/`

#### Scenario: Repository moved between projects
- **WHEN** `github.com/chrisfls/x` is an entry of `a` and the user runs `zettel file b github.com/chrisfls/x`
- **THEN** the entry is in `b` only, and notes already in `a` stay there

#### Scenario: Some branches only
- **WHEN** the user runs `zettel file desktop @steam-*` in a worktree of `github.com/chrisfls/dotfiles`
- **THEN** `desktop/project.toml` lists `github.com/chrisfls/dotfiles@steam-*`

#### Scenario: Kept in the inbox
- **WHEN** the user runs `zettel file inbox` in an unmapped clone of `github.com/chrisfls/scratch`
- **THEN** `inbox/project.toml` lists it, its notes stay in the inbox, and `new` and `where` no longer print suggestions there

#### Scenario: Source claimed by another archive
- **WHEN** `timeline-zettelkasten` claims `github.com/timeline-holdings/*` and the user runs `zettel file --archive zettelkasten notes github.com/timeline-holdings/core`
- **THEN** nothing changes, the command exits nonzero and the error names `timeline-zettelkasten` and its claim

### Requirement: Inbox filing on sync
`zettel sync` SHALL move inbox notes whose `repo` resolves to a project of the same archive by its entries, and MUST NOT move a note to another archive.

#### Scenario: Mapping made on another machine
- **WHEN** another machine added a repository to a project and this machine's inbox holds notes from that repository
- **THEN** the sync that merges it moves those notes into the project and pushes the move

#### Scenario: Note from another archive's repository
- **WHEN** the inbox of `zettelkasten` holds a note whose `repo` resolves to `timeline-zettelkasten`
- **THEN** the note stays where it is and `zettel check` reports it
