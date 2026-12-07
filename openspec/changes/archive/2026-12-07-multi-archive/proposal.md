# Proposal

## Why

`zettel` 0.6.0 uses one archive per machine, so a machine that works for two identities writes every note into whichever archive it has. The user keeps Timeline work in one private repository and everything else in another, and notes must never cross between them.

Summary files are named by date alone, such as `2026-12-06.md`, so every project has one with the same name, and the CLI has to link them by full path. Those links break when a project folder moves.

## What Changes

- `ZETTEL_HOME` accepts a list of archive folders, separated like `PATH`: `;` on Windows, `:` on macOS and Linux. The first entry is the default archive. A single folder works as in 0.6.0.
- An archive claims the repositories and folders that its scopes' `project.toml` and `project.local.toml` list, the inbox's included, so `inbox/project.toml` can claim a whole owner with a pattern such as `github.com/timeline-holdings/*`. A command picks the archive whose claim matches the current repository or folder, else the default archive, and refuses to write when two archives claim it.
- `new`, `where`, `find` and `file` print which archive they used and why when more than one is listed. `--archive <name>` overrides the choice. `find --all-archives` searches every archive.
- `sync`, `summarize` and `check` cover every listed archive. `check` also reports claims that overlap between archives and notes whose repository belongs to another archive.
- **BREAKING** for summary files: their names start with the scope name, such as `core-2026-12-06.md`, `core-2026-12.md` and `core-2026.md`. `sync` renames existing summaries once and rewrites the child lists that link them, without calling a model. Summary links become bare names.
- The `zettel-write` and `zettel-search` skills explain the archive line, the refusal, `--archive` and `--all-archives`.

Out of scope:
- Nested projects.
- Renaming `chrisfls/zettelkasten`, moving `kxress/zettelkasten` to Forgejo, and moving notes between archives. These follow once this change ships, with the user's approval.
- The Amp plugin, whose orbs keep one archive.

## Capabilities

### New Capabilities
- `archives`: listing several archives on one machine, how a repository or folder resolves to one of them, refusing ambiguous writes, and how commands report and cover several archives.

### Modified Capabilities
- `summaries`: summary file names start with the scope name, child lists link by name, and existing summaries are renamed without a model call.
- `archive`: `new` can fail on an ambiguous or missing archive, `where` reports the archive and why it was chosen, `check` covers every archive and old summary names, and summary links are bare names.
- `project-folders`: project resolution runs inside the resolved archive, `file` refuses a source another archive claims, and inbox filing stays inside one archive.
- `sync`: only the default archive is created or cloned on first use, and summary conflicts use the new names.
- `agent-plugin`: the capture and recall skills cover the archive line, the refusal, `--archive` and `--all-archives`.

## Impact

- Code: `cmd/zettel/archive.go` (archive list), `project.go` (archive resolution before project resolution), `summary.go` (names and rename), `commands.go` and `main.go` (flags, output, commands over every archive), `sync.go`, `links.go`.
- Archives: every summary file is renamed by the first `sync` after upgrading, on each machine's archive. Notes, topics and their links are unchanged. In `chrisfls/zettelkasten`, no note or topic links a summary; `kxress/zettelkasten` was not checked.
- Skills: `skills/zettel-write/SKILL.md`, `skills/zettel-search/SKILL.md`.
- README: the `ZETTEL_HOME` setup and the settings table.
