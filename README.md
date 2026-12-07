# Agent Zettelkasten

Git-synced Markdown Zettelkasten for coding agents. `zettel` is the CLI, and the plugin for Claude Code, Codex and Amp gives agents two skills in `skills/` that tell them when to use it. The agent decides what to record. The only hook is the Amp plugin's setup when an orb thread starts.

The archive is one Git repository of plain Markdown. Its top-level folders are projects. It opens as a vault in Obsidian, and Foam reads it too.

## Set up

Download `zettel` for your system from the [releases](https://github.com/chrisfls/agent-zettelkasten/releases) and put it on your PATH. To build it instead:

```sh
mise install
mise run build      # writes dist/zettel
```

The archive is `zettelkasten` in your Documents folder, or `ZETTEL_HOME`. On Windows that is the real Documents folder, even when it has been moved to OneDrive or another drive; on Linux it follows `XDG_DOCUMENTS_DIR`. The first command creates it. To sync it, add a private remote:

```sh
git -C ~/Documents/zettelkasten remote add origin <url>
zettel sync
```

On another machine, set `ZETTEL_REMOTE_URL` to that remote. When the archive folder is missing or empty, the first command clones it instead of creating an empty archive, and exits with an error when the clone fails:

```sh
export ZETTEL_REMOTE_URL=<url>
zettel where
```

To keep several archives, such as one for work, list their folders in `ZETTEL_HOME`, separated as in `PATH`: `:`, or `;` on Windows.

```sh
export ZETTEL_HOME=~/zettelkasten:~/timeline-zettelkasten
```

The first folder is the default archive, and the only one that the first command creates or clones; clone the others yourself. Each archive is named after its folder, so two folders with the same name are an error.

Install the plugin in your agent:

```sh
# Claude Code
claude plugin marketplace add chrisfls/agent-zettelkasten
claude plugin install zettelkasten@agent-zettelkasten

# Codex
codex plugin marketplace add chrisfls/agent-zettelkasten
codex plugin add zettelkasten@agent-zettelkasten
```

For Amp, see [Amp](#amp).

The skills are `zettel-write`, which records notes, and `zettel-search`, which finds them. To move notes from older vaults, see [docs/migrating-vaults.md](docs/migrating-vaults.md).

## Amp

Amp loads `zettel-write` and `zettel-search` from your Amp User Skills repository wherever it runs. The maintainer publishes them there with `mise run publish-amp`, as [Develop](#develop) describes.

On your computer and on an Amp runner, which runs threads on your own machine, set up `zettel` and `ZETTEL_HOME` as in [Set up](#set-up). For a runner started by launchd, set `ZETTEL_HOME` in the launch agent's `EnvironmentVariables`.

An Amp orb is a remote machine that can disappear at any time, so GitHub keeps its only lasting copy of a note. The Amp plugin `zettelkasten`, in your Amp User Plugins repository, sets up each orb when a thread starts. It does nothing outside orbs. In an orb, it does these steps:

1. Download `zettel` from this repository's release with `gh`, and check it against `checksums.txt`.
2. Write a `zettel` wrapper to `~/.local/bin`.
3. Clone the archive, or check that its `origin` is `ZETTEL_REMOTE_URL`.
4. Push commits that a resumed orb left unpushed.

A failure shows as an Amp notification. The wrapper sets these defaults. A value from your Amp environment variables replaces a default:

| Variable | Orb default |
|---|---|
| `ZETTEL_HOME` | `~/zettelkasten`, one archive |
| `ZETTEL_REMOTE_URL` | `https://github.com/chrisfls/timeline-zettelkasten.git` |
| `ZETTEL_REQUIRE_PUSH` | `1`, so a write that does not reach GitHub exits with an error |
| `ZETTEL_SUMMARIZER` | `amp -x -m low` |

To use another archive, set `ZETTEL_REMOTE_URL` in your Amp environment variables.

An orb reaches GitHub through your Amp GitHub connection, not through a token. Set it up once:

1. Open <https://ampcode.com/settings/integrations> and connect GitHub.
2. Install the Amp GitHub app on the account that owns the archive and `agent-zettelkasten`.
3. Give the app access to both repositories.

## Who owns what

The archive has two kinds of content.

- **Yours:** the Markdown of every note, topic and summary, with its hashtags and wikilinks, and everything in `metadata`. The CLI reads it for search, never suggests names for it, and never changes it, except to redact credentials and to set the text of links to notes. It judges it only by lint rules you write in `zettel.toml`.
- **The CLI's:** folders, file names and IDs, the front matter keys `title`, `description`, `tags` and `repo`, the child lists in summaries, the text of links to notes, project config and Git. `sync` fixes these where it can, and `check` reports the rest. None of it is configurable.

Topics are yours alone: agents link to them but never write them.

## Layout

```text
<archive>/
  zettel.toml                 optional: extra front matter keys and lint rules, summarizer
  zettel.local.toml           optional: this machine's summarizer, not synced
  inbox/                      notes that belong to no project yet
  <project>/
    project.toml              repos = [...], synced
    project.local.toml        paths = [...], this machine only
    zettels/yyyy/yyyy-mm/yyyy-mm-dd/<id>.md
    summaries/daily/yyyy/yyyy-mm/<scope>-yyyy-mm-dd.md
    summaries/monthly/yyyy/<scope>-yyyy-mm.md
    summaries/yearly/<scope>-yyyy.md
    topics/<name>.md          written only by you
```

The inbox and every project have the same layout. Project names match `[a-z0-9][a-z0-9._-]*`; renaming a project is moving its folder.

## Notes

```markdown
---
title: picom blur hides Steam's popup menus
description: Steam's menus are override-redirect windows that picom blurred away; excluding them by class_g fixed it
tags: [problem, fact, done]
repo: github.com/chrisfls/steam-twill@steam-theme
metadata:
  ticket: 42
---

Body with [[20261203T155100123Z]], [[reporting]] and #steam.
```

- **ID:** the file name, a UTC time to the millisecond. The folder is its UTC date.
- **`title`:** a short statement of the note's point, never only its topic, such as `Keep master as the default branch in chrisfls repos` rather than `Branch naming`. One line; a warning over 80 characters.
- **`description`:** a one-line summary with the cause, outcome or context the title leaves out. A warning over 200 characters.
- **`tags`:** one or more from a fixed set. Kinds say what the note states. A stage says where the work the note tracks stands, and a note holds at most one stage, alone or with kinds:

  | Tag | Family | Meaning |
  |---|---|---|
  | `decision` | kind | a choice made, by whom, and why |
  | `problem` | kind | a failure and its symptom |
  | `fact` | kind | what is true, found or stated, with its source |
  | `procedure` | kind | ordered steps to run again |
  | `ongoing` | stage | work underway, the next step is the agent's |
  | `waiting` | stage | work that needs an answer, an approval or an unblock |
  | `done` | stage | work finished |
  | `dropped` | stage | work cancelled or superseded |

  A fixed bug is `problem`, `fact` and `done`. To close work, edit the same note: replace its stage and add one outcome line.

- **`repo`:** the repository and branch the note is about, written by `new`. It lets filing move inbox notes and `find --repo` search across projects.
- **`metadata`:** any mapping you like, set with `new --meta key=value` (`.` nests, values are YAML) or by hand, and searched with `find --meta`. The CLI never changes it.
- **Other keys:** Obsidian's `aliases` and `cssclasses`, and the keys in `keys` in `zettel.toml`, are kept as written. Any other key draws a warning; move it into `metadata`.
- **Hashtags** in the body are subjects to search by. **Wikilinks** point at one note, by bare ID, or at a topic by name; use the full path from the archive root when a name repeats.

Summaries have the same front matter without `tags` and `repo`. Topics' front matter is free.

### Link titles

`sync` sets the text of every link to a note to that note's title, so `[[20261203T155100123Z]]` becomes `[[20261203T155100123Z|picom blur hides Steam's popup menus]]`, which both editors show as the title. When a title changes, every link to it follows. Links to topics, summaries and other files, embeds and links within a note keep their text.

### Lint

`zettel.toml` is optional:

```toml
keys = ["publish"]          # extra front matter keys to keep

[lint]
tags = ["steam", "ssh"]     # allowed hashtags, besides the tag set; nested ones too
metadata = ["ticket"]       # allowed metadata keys
links = true                # report broken and ambiguous links
```

Without a rule, that content is free. `new` and `sync` warn about findings, `check` reports them, and `where` prints the rules so agents follow them.

## Projects

A project says which repositories and folders it holds:

```toml
# project.toml
repos = ["github.com/chrisfls/steam-twill", "github.com/chrisfls/dotfiles@steam-*"]
```

```toml
# project.local.toml
paths = ['G:\repos\desktop']
```

A `repos` entry is a remote without scheme, user or `.git`, optionally with `@<branch>`; `*` matches anything but `/`. Every clone, worktree and branch of a repository with a remote resolves to its project on any machine, with no setup. `paths` are for folders and repositories without a remote, and stay on one machine.

A command picks its project in this order:

1. `--project <name>`;
2. inside the archive, the project folder you are in;
3. in a repository, an entry with a matching branch, then an exact entry, then a pattern;
4. a local path holding the repository or folder, deepest first;
5. the inbox.

Two projects matching at one step is a warning, and the note goes to the inbox. When a repository is in no project, `new` and `where` suggest where it likely belongs.

With several archives, a command first picks the archive, then the project inside it. The archive is the one `--archive <name>` names, else the one you are in, else the one whose entries match the repository or folder, in steps 3 and 4 above, else the default archive. `--project` names a project of that archive only. When two archives match at one step, `new` and `file` refuse and name both claims; `find` and `where` warn and use the default archive. `new` and `file` also refuse while a listed archive is missing, because its entries are unknown, and `file` refuses a repository or folder that another archive claims.

`zettel file <project> [<repo> | @<branch> | <path>]` adds the current repository or folder, or the one given, to a project, creating it if new, and removes it from any other. It then moves inbox notes whose `repo` the project now claims. `zettel file inbox` keeps a repository in the inbox on purpose and stops the suggestions. Removing an entry is a hand edit.

## Commands

```text
zettel new --title <t> --description <d> --tag <tag>... [--meta k=v]... [--file f] [--project p] [--archive a]
zettel find [<query>...] [--date d] [--tag t]... [--meta k[=v]]... [--links-to x] [--repo r] [--project p | --all] [--archive a | --all-archives]
zettel where [--archive a]
zettel file <project> [<repo> | @<branch> | <path>] [--archive a]
zettel sync
zettel summarize
zettel check
```

- `new` takes the body from stdin or `--file`, prints the note's path, and says which project it went to and why.
- `find` lists notes newest first, or ranked when given a query. Quoted phrases must appear exactly; the `query:` line shows how the query was read. `find <id>` lists notes like that one. Dates are local days, months or years, with `..` for ranges.
- `where` prints the current project, its latest summary and notes, the tag set, the hashtags and metadata keys in use, and the lint rules.
- `check` reports problems anywhere in the archive and exits nonzero.
- With several archives, `new`, `find`, `where` and `file` print an `archive:` line with the archive's name, its folder and why it was chosen.
- `find --all-archives` searches every scope of every archive and lists each archive's results under its own `archive:` line, ranked on their own.
- `sync`, `summarize` and `check` run over every archive, each under its `archive:` line. One archive that fails to push does not stop the others. With several archives, `check` also reports an entry that another archive claims too, and a note whose `repo` resolves to another archive.

`--help` after any command prints the usage.

## Search

Search uses an index in `.git/zettel/index.db`. It is disposable: never committed, rebuilt when missing or from another version, and brought up to date by every command. A query combines BM25 full-text search with a small embedding model built into the binary, so it matches meaning as well as words.

## Summaries

`zettel summarize` writes a summary for each finished UTC day of a project from its notes, each month from its days and each year from its months. Every summary ends with its sources and their Git blob hashes:

```markdown
#### Zettels

- [[20261203T155100123Z|picom blur hides Steam's popup menus]] `a1b2c3d4e5f6`
```

A summary is rewritten only when that list no longer matches its sources, so the model runs only for what changed; `git cat-file -p a1b2c3d4e5f6` shows what was summarized. A summary is named after its project and period, such as `desktop-2026-11-30.md`, so its parent links it by name; `sync` renames summaries from before 0.7.0, and `check` lists them until then. A rewrite keeps the summary's `metadata`.

The summarizer is `claude -p --safe-mode --tools "" --no-session-persistence --model haiku`, run in an empty folder with the prompt on stdin. To use another command that reads a prompt on stdin, such as `codex exec`, set `summarizer` in `zettel.local.toml` for this machine, or in `zettel.toml` for every machine:

```toml
summarizer = 'claude -p --safe-mode --tools "" --no-session-persistence --model haiku --effort low'
```

`ZETTEL_SUMMARIZER` overrides both files, then `zettel.local.toml` overrides `zettel.toml`. `zettel where` prints the active command and its source. Text a reply has before its front matter is dropped. A reply without a title, description or body is not saved; it stays due, with a warning, for the next run. `new` and `sync` never call a model: they say when summaries are due, and the skill runs `zettel summarize`.

## Sync

Every write commits, fetches, merges and pushes; reads fetch at most once a minute. Before committing, `sync` tidies changed notes: it puts the front matter keys in order, converts line endings, redacts credentials and converts notes in the old `summary:` form. It also files inbox notes and sets link titles. The same pass runs over what a merge brings in, before the push.

Merges never stop for notes: zettels, topics and `project.toml` merge by union, and a summary conflict takes the other machine's side, since it is rewritten anyway. Without a remote, sync only commits. A sync that fails is a warning; local work stays committed.

Install 0.7.0 on every machine of an archive before any of them syncs it with 0.7.0. The first 0.7.0 sync renames the summaries to `<project>-<period>.md`. A 0.6.0 machine finds no summaries under the old names, so it calls the model and writes them again. The next 0.7.0 sync keeps the renamed copy, so the cost is the extra model calls.

On a machine whose disk can disappear, set `ZETTEL_REQUIRE_PUSH=1`. Then `new`, `file`, `sync` and `summarize` exit with an error when their changes did not reach `origin`, or when the archive has no `origin`. They still commit locally and print their normal output first, and reads still only warn. Without the variable, nothing changes.

## Develop

Changes start as [OpenSpec](https://github.com/Fission-AI/OpenSpec) changes in `openspec/changes/`. The rules and skills for agents working on this repository are in `.rulesync/` and `rulesync.jsonc`; deploy them to the agents on your machine with [rulesync-deploy](https://github.com/chrisfls/rulesync-deploy), which keeps the generated files out of Git:

```sh
mise install
GITHUB_TOKEN=$(gh auth token) npx --yes rulesync-deploy
mise run check      # vet, tests, plugin and spec validation
```

The plugin's skills are `skills/*/SKILL.md`, edited directly. Keep the version in `cmd/zettel/main.go` and the plugin manifests the same; a test checks it. Pushing a tag `v<version>` builds the binaries and publishes a release.

After a release, publish the skills and the Amp plugin to your Amp User Skills and User Plugins repositories. The task needs `amp login`. It changes only `zettel-write/` and `zettel-search/` in User Skills and `zettelkasten/` in User Plugins, and never force-pushes:

```sh
mise run publish-amp
```

If your mise config sets `enable_tools`, allow this repository's tools first:

```sh
export MISE_ENABLE_TOOLS='go,node,npm:@fission-ai/openspec'
```
