# archives Specification

## Purpose
How one machine lists several archives, how a repository or folder resolves to one of them, and how commands report and cover several archives, so that notes from one identity never land in another's archive.

## Requirements

### Requirement: Archive list
`ZETTEL_HOME` SHALL be a list of archive folders separated by the platform's path-list separator, `;` on Windows and `:` elsewhere, with empty entries ignored. The first entry SHALL be the default archive. Each archive SHALL be named by its folder's base name, and two entries with the same name SHALL make every command fail. Without `ZETTEL_HOME`, the only archive SHALL be `zettelkasten` in the Documents folder.

#### Scenario: Two archives on macOS
- **WHEN** `ZETTEL_HOME` is `~/Desktop/repos/zettelkasten:~/Desktop/repos/timeline-zettelkasten`
- **THEN** `zettelkasten` is the default archive and `timeline-zettelkasten` is a second archive

#### Scenario: Two archives on Windows
- **WHEN** `ZETTEL_HOME` is `G:\repos\zettelkasten;G:\repos\timeline-zettelkasten`
- **THEN** the drive letters are kept and the two folders are the archives

#### Scenario: One archive
- **WHEN** `ZETTEL_HOME` names one folder
- **THEN** every command behaves and prints as it did in 0.6.0

#### Scenario: Same name twice
- **WHEN** `ZETTEL_HOME` lists `/a/zettelkasten:/b/zettelkasten`
- **THEN** every command exits nonzero and names both folders

### Requirement: Archive claims
An archive SHALL claim the repositories listed in any of its scopes' `project.toml`, the inbox's included, and the folders listed in any of its scopes' `project.local.toml`.

#### Scenario: Owner pattern
- **WHEN** `inbox/project.toml` of `timeline-zettelkasten` lists `github.com/timeline-holdings/*` and a note is created in an unmapped clone of `github.com/timeline-holdings/billing`
- **THEN** the note is written to the inbox of `timeline-zettelkasten`

#### Scenario: Project entry
- **WHEN** project `core` of `timeline-zettelkasten` lists `github.com/timeline-holdings/core` and a note is created in a clone of it
- **THEN** the note is written to `core` in `timeline-zettelkasten`

### Requirement: Archive resolution
The CLI SHALL choose the archive in this order: `--archive <name>`; the archive containing the current directory; over the repository's remotes and every archive's repository claims, a branch entry, then an exact entry, then a pattern; the folder claim that contains the repository's main location or the current directory, deepest first; else the default archive. It SHALL then resolve the scope inside that archive.

#### Scenario: Exact entry beats another archive's pattern
- **WHEN** `timeline-zettelkasten` claims `github.com/timeline-holdings/*` and project `dotfiles` of `zettelkasten` lists `github.com/timeline-holdings/dotfiles`
- **THEN** a note from a clone of `github.com/timeline-holdings/dotfiles` is written to `dotfiles` in `zettelkasten`, and `zettel check` reports the overlap

#### Scenario: Unclaimed repository
- **WHEN** no archive claims `github.com/chrisfls/scratch` and a note is created in a clone of it
- **THEN** the note is written to the default archive, resolved there as in 0.6.0

#### Scenario: Folder with no repository
- **WHEN** a note is created in a folder that no archive claims and that is not in a repository
- **THEN** the note is written to the inbox of the default archive

#### Scenario: Unknown archive name
- **WHEN** an agent runs `zettel new --archive timeline` and no listed archive has that name
- **THEN** no note is written, the command exits nonzero and the error lists the archive names

### Requirement: Ambiguous archive
When several archives claim the current repository or folder at the same step of archive resolution, `new` and `file` SHALL write nothing and exit nonzero, naming the archives and their claims, and read commands SHALL warn and use the default archive.

#### Scenario: Two archives claim a repository
- **WHEN** both archives list `forgejo.dev.kress.wtf/kress/dotfiles` as an exact entry and an agent runs `zettel new` in a clone of it
- **THEN** no note is written, the command exits nonzero, and the error names both archives and says to remove one claim or pass `--archive`

#### Scenario: Searching in an ambiguous repository
- **WHEN** two archives claim the repository and an agent runs `zettel find picom`
- **THEN** a warning names both archives and the results come from the default archive

### Requirement: Missing archives
Only the default archive SHALL be created or cloned on first use. When another listed archive's folder is not a Git repository, `new` and `file` SHALL write nothing and exit nonzero, naming the folder, and other commands SHALL warn and skip it.

#### Scenario: Second archive not cloned
- **WHEN** `ZETTEL_HOME` lists a second folder that does not exist and an agent runs `zettel new`
- **THEN** no note is written, nothing is created, and the error names the folder and says to clone the archive into it

#### Scenario: Sync with a missing archive
- **WHEN** the second listed archive is missing and the user runs `zettel sync`
- **THEN** the default archive is synced and a warning names the missing folder

### Requirement: Archive in output
When more than one archive is listed, `new`, `file`, `where` and `find` SHALL print an `archive:` line with the archive's name, its folder and why it was chosen, before their other output.

#### Scenario: Note in the second archive
- **WHEN** an agent runs `zettel new` in a clone of `github.com/timeline-holdings/core`
- **THEN** the output has `archive: timeline-zettelkasten (<folder>), github.com/timeline-holdings/core@master matches github.com/timeline-holdings/*`, then the note's path and its scope

#### Scenario: Default archive
- **WHEN** an agent runs `zettel where` in a folder that no archive claims
- **THEN** the `archive:` line names the default archive and says it is the default

### Requirement: Commands over every archive
`zettel sync`, `zettel summarize` and `zettel check` SHALL run over every listed archive that exists, one at a time, each with its own Git lock, remote, settings and summarizer, and SHALL head each archive's output with its `archive:` line when more than one is listed. Commands that write a note or a mapping SHALL sync only the archive they wrote.

#### Scenario: Sync two archives
- **WHEN** both archives have unpushed notes and the user runs `zettel sync`
- **THEN** each archive is committed, merged and pushed to its own `origin`

#### Scenario: One archive offline
- **WHEN** the remote of `timeline-zettelkasten` is unreachable and the user runs `zettel sync`
- **THEN** the default archive is pushed, a warning names `timeline-zettelkasten`, and the command exits zero unless `ZETTEL_REQUIRE_PUSH` is `1`

### Requirement: Search across archives
`zettel find` SHALL search the resolved archive only. `--all-archives` SHALL search every scope of every listed archive that exists and print each archive's results as a group under its `archive:` line, each group ranked and limited on its own.

#### Scenario: Search one archive
- **WHEN** an agent in a clone of `github.com/timeline-holdings/core` runs `zettel find --all deploy`
- **THEN** only notes of `timeline-zettelkasten` are listed

#### Scenario: Search every archive
- **WHEN** an agent runs `zettel find --all-archives deploy`
- **THEN** the results of each archive are listed under its own `archive:` line

### Requirement: Cross-archive check
`zettel check` SHALL report a repository entry claimed exactly in more than one archive, an entry in one archive that another archive's pattern also matches, and a note whose `repo` resolves to another archive.

#### Scenario: Entry in the wrong archive
- **WHEN** project `notes` of the default archive lists `github.com/timeline-holdings/core` and `timeline-zettelkasten` lists `github.com/timeline-holdings/*`
- **THEN** `zettel check` names the entry and both archives and exits nonzero

#### Scenario: Note in the wrong archive
- **WHEN** a note in the default archive has `repo: github.com/timeline-holdings/core@master` and that repository resolves to `timeline-zettelkasten`
- **THEN** `zettel check` names the note and exits nonzero
