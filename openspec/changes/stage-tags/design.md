# Design

## Context

See proposal.md for why. The tag set is one enumeration in `cmd/zettel/tags.go`: `tag` constants, `tagNames`, `tagMeanings`, `tagGuide`, `parseTag`, `orderTags`, `zettelTagIssues` (which `sync` and `check` use), `newTags` (which `new --tag` uses) and `convertOld`. Nothing else names a tag, apart from tests, fixtures, the README, the docs and the two skills. `find --tag` matches front matter tags and hashtags by name or by `name/…` prefix (`cmd/zettel/queries.go:62`), so a new name must not equal an archive hashtag. The 62 hashtags of the archive include none of the eight names.

The set was chosen by research on `~/Desktop/repos/zettelkasten` (1253 notes at 2026-12-06). Its numbers are estimates: the stage and kind signals below are regular expressions on titles, descriptions and the start of bodies, and 46 notes were read by hand.

## Goals / Non-Goals

**Goals:**
- A note's kind and its stage are separate, so `find --tag waiting` lists open work and `find --tag fact` lists facts.
- Every tag is in use, and two agents tagging the same note pick the same ones.
- `~/Desktop/repos/zettelkasten` carries only the new names after the change.

**Non-Goals:**
- No stage on `procedure` or on a `fact` that tracks no work, and no stage required on `problem`.
- No alias, no `metadata.status` key and no lifecycle history: the stage is the current one, and git holds the past.
- No change to hashtags, `metadata`, note IDs or summaries.
- No migration code in the CLI.

## Decisions

**1. The set has eight tags in the order `decision`, `problem`, `fact`, `procedure`, `ongoing`, `waiting`, `done`, `dropped`.** `tagCount` stays the last constant, and a `stageStart` constant marks `tagOngoing`, so `t >= stageStart` says whether a tag is a stage. `orderTags` writes kinds first, then the stage, and the guide prints the two families under their own headings. Alternative: a `metadata.status` key. Rejected because `metadata` is the user's, the CLI never validates it, and a user would have to invent the key and its values.

**2. A note holds at most one stage, and `newTags` and `zettelTagIssues` enforce it.** `newTags` returns an error that names the two stages and lists the set. `zettelTagIssues` adds one issue per extra stage, so `sync` warns and `check` reports; neither changes the file. A stage alone is valid, so the rule "at least one tag of the set" needs no kind.

**3. The five old names leave the set with no alias.** `parseTag` knows only the eight names, so `question`, `idea`, `progress`, `discovery` and `reference` fall into the existing out-of-set handling: `new` lists the set with each meaning, and `sync` and `check` report the value. No code names a retired tag. Alternative: map the old names to the new ones. Rejected by the user.

**4. The v0.3 conversion copies hashtags that are in the new set and drops the `#checkpoint` mapping.** `convertOld` still turns a v0.3 header into front matter. A v0.3 body ending `#decision #checkpoint` becomes `tags: [decision]`, and the body keeps `#checkpoint` as a hashtag. No v0.3 archive remains, so a closer mapping has no user.

**5. Closing work edits the same note.** The `zettel-write` skill carries the rule, and the CLI adds nothing: `tidy` already rewrites strict front matter of an edited note, and `skills/zettel-write/SKILL.md:66` already says to edit, not write a second note. When the answer is itself a decision or a fact, the agent writes a linked note and edits the old one in the same turn to add the link.

**6. The archive is retagged by a one-off script plus agent judgment, outside the CLI.** The script is `~/scratch/zk-retag/retag.py`, is not committed to this repository, and runs once. It prints what it would change unless given `--apply`. It maps a note by its tags and these signals, read from title, description and body, and writes the rest to a judgment list:

| Old tags | Signal | New tags |
|---|---|---|
| `decision` or `problem` only | none | unchanged |
| `discovery` | declarative title | `fact` in its place |
| `reference` | body has `## Steps` or `**When:**` | `procedure` in its place |
| `reference` | declarative title, no steps | `fact` in its place |
| `question` or `idea` | no later note links to it | `waiting` in its place |
| `progress` | one stage signal in title or description (done, waiting, ongoing or dropped words) | that stage in its place |
| any of the above | none of the rows applies, two signals, an imperative `reference` title without steps, a `question` or `idea` that a later note links to, a `progress` note without a signal, or a `decision` that describes a proposal | judgment list |

The dry run on 2026-12-06 measured 1253 notes: 487 retag by rule, 354 need judgment (the reasons overlap: 220 `progress` notes without a stage word, 61 with "fix" in the title and no `problem`, 65 `question` or `idea` notes that a later note links to, 21 `progress` notes with several stage words, and 16 for other reasons), and 412 keep their tags. The research estimate of about 1050 and about 300 counted notes with no old tag as rule-based. A note with `problem` and no stage is left without one.

Agents retag the judgment list in batches, each from the note's content, in a session of the archive's workspace. Each batch is one commit, and the user reads a sample of the batches before the change is archived. Alternative: leave the judgment notes with their old tags. Rejected because `check` would report them until they change.

## Risks / Trade-offs

- [The signal rules guess wrong on some notes] → The script prints every change on a dry run, a scratch copy checks the rules on a sample of 30 notes first, the user reads a sample of the applied notes, and `git revert` of the retag commits restores the old tags.
- [`fact` holds about 290 notes, 23% of the archive] → `find --tag fact` is broad by design. Hashtags and `--meta` narrow it, and a stage tag never lands on a `fact` that tracks no work.
- [The stage is a statement that goes stale] → A note that is `ongoing` for months is wrong until someone edits it. The skill tells agents to edit the stage when the work moves, and `find --tag ongoing --date <old range>` lists the notes to check.
- [The old binary reads the new tags as outside the set] → It warns on every changed note. Rebuild `~/.local/bin/zettel` before the retag, and use no older build against the archive afterwards.
- [Another clone of the archive holds notes with old tags] → The one machine that uses `zettel` has the only clone. A later clone of the archive needs `git pull` before any note is written.

## Migration Plan

1. Land the code, spec, doc and skill changes; run `mise run check`.
2. Rebuild `zettel` into `~/.local/bin/zettel`.
3. In the archive's workspace, with the archive clean and pushed: run the script as a dry run, apply the rule-based changes, run `zettel sync`, then retag the judgment list in batches.
4. Run `zettel check` and `grep` for the five old names in front matter until both are clean.
