## MODIFIED Requirements

### Requirement: Note format
A note SHALL be `zettels/<yyyy>/<yyyy-mm>/<yyyy-mm-dd>/<id>.md` in a scope, its ID its UTC time to the millisecond as `yyyymmddThhmmssSSSZ`, and SHALL start with YAML front matter whose keys are `title`, `description`, `tags`, `repo` and `metadata`, in that order, then Obsidian's `aliases` and `cssclasses` and the `keys` listed in `zettel.toml`, kept as written, then a blank line and the body. `sync` SHALL warn and `check` SHALL report any other top-level key, and the CLI MUST NOT move it.

#### Scenario: Old header form
- **WHEN** a changed note starts with `summary: <text>` and a `---` line and its body ends with `#decision #checkpoint #correction`
- **THEN** `zettel sync` replaces the header with front matter holding that text as `description` and `tags: [decision]`, leaves the body unchanged and warns that it has no `title`

#### Scenario: Editor key kept
- **WHEN** a changed note has a top-level `aliases: [ssh fix]`
- **THEN** `zettel sync` keeps it after `metadata` and reports nothing

#### Scenario: Key allowed by the user
- **WHEN** `zettel.toml` has `keys = ["publish"]` and a note has `publish: true`
- **THEN** nothing is reported

#### Scenario: Unknown key
- **WHEN** a changed zettel has a top-level `status: draft`
- **THEN** `zettel sync` commits the file with the key in place and warns, and `zettel check` reports it

#### Scenario: Topic front matter
- **WHEN** a topic has a top-level `status: draft`
- **THEN** nothing is reported, because topics belong to the user

### Requirement: Front matter tags
Front matter `tags` on a zettel SHALL hold one or more values from the fixed, unconfigurable tag set below, each with the built-in one-line meaning. The kinds say what the note states. The stages say where the work the note tracks stands. A zettel SHALL hold at most one stage and MAY hold a stage with no kind. Summaries SHALL have none, and topics' front matter is free. `new` SHALL require `--tag` and reject other values and a second stage; `sync` SHALL warn and `check` SHALL report a zettel without front matter tags, with others, or with two stages. The names `discovery`, `reference`, `question`, `idea` and `progress` SHALL be outside the set, with no alias. Hashtags MUST NOT count as front matter tags.

| Family | Tag | Meaning |
|---|---|---|
| kind | `decision` | a choice made, by whom, and why |
| kind | `problem` | a failure and its symptom |
| kind | `fact` | what is true, found or stated, with its source |
| kind | `procedure` | ordered steps to run again |
| stage | `ongoing` | work underway, the next step is the agent's |
| stage | `waiting` | work that needs an answer, an approval or an unblock |
| stage | `done` | work finished |
| stage | `dropped` | work cancelled or superseded |

#### Scenario: Tagged note
- **WHEN** an agent runs `zettel new` with `--tag problem --tag decision`
- **THEN** the front matter holds `tags: [decision, problem]`

#### Scenario: Kinds and a stage
- **WHEN** an agent runs `zettel new` with `--tag done --tag fact --tag problem`
- **THEN** the front matter holds `tags: [problem, fact, done]`

#### Scenario: Stage alone
- **WHEN** an agent runs `zettel new` with `--tag waiting`
- **THEN** the front matter holds `tags: [waiting]`

#### Scenario: Two stages
- **WHEN** an agent runs `zettel new` with `--tag ongoing --tag done`
- **THEN** no note is written, the command exits nonzero, lists the set and says a note holds one stage

#### Scenario: Two stages in a changed zettel
- **WHEN** a changed zettel has `tags: [problem, waiting, done]`
- **THEN** `zettel sync` keeps both values and warns, and `zettel check` reports it

#### Scenario: Retired name
- **WHEN** an agent runs `zettel new` with `--tag question`
- **THEN** no note is written, the command exits nonzero and lists the set with each value's meaning

#### Scenario: Retired name in a changed zettel
- **WHEN** a changed zettel has `tags: [discovery]`
- **THEN** `zettel sync` keeps the value and warns that it is not in the tag set, and `zettel check` reports it

#### Scenario: Value outside the set
- **WHEN** an agent runs `zettel new` with `--tag decisions`
- **THEN** no note is written, the command exits nonzero and lists the set with each value's meaning

#### Scenario: Subject passed as a tag
- **WHEN** an agent runs `zettel new` with `--tag decision --tag steam`
- **THEN** no note is written, the command exits nonzero, lists the set and says to write `#steam` in the body

#### Scenario: No tag
- **WHEN** an agent runs `zettel new` without `--tag`
- **THEN** no note is written, the command exits nonzero and lists the set

#### Scenario: Hand-written zettel with only hashtags
- **WHEN** a changed zettel has no front matter `tags` and `#decision` in its body
- **THEN** `zettel sync` commits it and warns, and `zettel check` reports it

#### Scenario: Subject added in Obsidian
- **WHEN** a changed zettel has `tags: [decision, steam]`
- **THEN** `zettel sync` keeps both values and warns about `steam`, and `zettel check` reports it

#### Scenario: Topic tags
- **WHEN** a topic file has `tags: [draft, steam]` in its front matter
- **THEN** nothing is reported

#### Scenario: Open work by stage
- **WHEN** an agent runs `zettel find --tag waiting`
- **THEN** it lists the notes that carry `waiting`, and not notes that mention the word only in their text

### Requirement: Front matter tag format
The CLI SHALL write front matter `tags` on one line as a YAML flow array, `[a, b]`, with the set's values in its order and each once, and any other values after them as written. It SHALL also read a comma-separated string, a single value and a block list, and `zettel sync` SHALL rewrite them in changed zettels into that form. `zettel check` SHALL report `tags` when it is a mapping or holds items that are not plain strings.

#### Scenario: Comma-separated tags
- **WHEN** a changed zettel has `tags: decision, problem`, as Foam writes them
- **THEN** `zettel find --tag problem` lists it and `zettel sync` rewrites the value to `[decision, problem]`

#### Scenario: Block list from Obsidian
- **WHEN** a changed zettel has `tags` as a block list of `decision` and `waiting`
- **THEN** both are read and `zettel sync` rewrites the value to `[decision, waiting]`

#### Scenario: Tags out of order
- **WHEN** a changed zettel has `tags: [problem, decision, problem]`
- **THEN** `zettel sync` rewrites the value to `[decision, problem]`

#### Scenario: Stage written first
- **WHEN** a changed zettel has `tags: [done, fact]`
- **THEN** `zettel sync` rewrites the value to `[fact, done]`

#### Scenario: Tags that are not strings
- **WHEN** a zettel has `tags: {kind: decision}`
- **THEN** `zettel check` reports that `tags` must be a list of names

### Requirement: Repo key
`zettel new` SHALL add `repo` when the current directory is in a Git repository with a remote, unless the repository's entries or paths resolve it to a scope other than the note's: the normalized remote that matched a scope, else `origin`, else the first remote, then `@` and the current branch, left out on a detached HEAD. A `repo` value SHALL have the form of a project entry without patterns, split into repository and branch at its first `@`.

#### Scenario: Note from a worktree
- **WHEN** an agent creates a note in a worktree of `github.com/chrisfls/dotfiles` on branch `steam-theme`
- **THEN** the front matter holds `repo: github.com/chrisfls/dotfiles@steam-theme`

#### Scenario: Detached HEAD
- **WHEN** an agent creates a note in a checkout of `github.com/chrisfls/dotfiles` with a detached HEAD
- **THEN** the front matter holds `repo: github.com/chrisfls/dotfiles`

#### Scenario: Branch with a slash
- **WHEN** an agent creates a note on branch `feature/icons` of `github.com/chrisfls/x`
- **THEN** the front matter holds `repo: github.com/chrisfls/x@feature/icons`, which the entry `github.com/chrisfls/x@feature/*` matches

#### Scenario: Folder without Git
- **WHEN** an agent creates a note with `--tag fact` in a folder that is not in a repository
- **THEN** the front matter holds only `title`, `description` and `tags`

#### Scenario: Note sent to another scope
- **WHEN** an agent in a clone of `github.com/chrisfls/dotfiles`, which resolves to project `dotfiles`, runs `zettel new --project inbox`
- **THEN** the note has no `repo` key and later syncs leave it in the inbox

#### Scenario: Unmapped repository
- **WHEN** an agent in an unmapped clone of `github.com/chrisfls/scratch` runs `zettel new --project desktop`
- **THEN** the note in `desktop` holds `repo: github.com/chrisfls/scratch@<branch>`

### Requirement: Hashtags
A hashtag SHALL follow Obsidian's syntax, which Foam also reads: `#` at a line start or after whitespace and a name of letters, digits, emoji, `_`, `-` and `/`, with a non-digit, no spaces, `/` for nesting, compared without case. Hashtags are user-built: any SHALL be accepted without a warning unless a lint rule restricts them. `zettel find --tag` SHALL match front matter tags and hashtags alike, as Obsidian and Foam do.

#### Scenario: Free hashtag
- **WHEN** a changed note contains `#steam-icons`
- **THEN** the tag is found and nothing is reported

#### Scenario: URL fragment
- **WHEN** a note contains `https://example.com/page#problem`
- **THEN** no tag is found

#### Scenario: Digits only
- **WHEN** a note contains `#1984`
- **THEN** no tag is found

#### Scenario: Nested tag
- **WHEN** a note contains `#Steam/icons`
- **THEN** `zettel find --tag steam` lists the note

#### Scenario: Hashtag with a name from the set
- **WHEN** a zettel has `tags: [fact]` and its body contains `#decision`
- **THEN** `zettel find --tag decision` lists it and nothing is reported
