---
name: zettel-write
description: >-
  Record a note in the user's Zettelkasten, the memory shared by all their agents.
  Use when you have fixed a bug, finished a task, found a cause or learned something
  reusable, and whenever the user states a decision, reason or constraint. The user
  expects this without asking: invoke it before your final reply. Skip only trivial
  exchanges, such as quick factual questions and typo fixes.
---

# Zettel write

You decide what is worth a note. Most meaningful work is; small talk, trivial edits and facts already recorded are not.

## Before writing

Run `zettel where`. It prints the project this folder belongs to, its latest notes, the tag set, the hashtags and metadata keys in use, and any lint rules. Then `zettel find` the subject. When a note already says it, edit that note instead of writing another.

## Write a note

In Bash:

```sh
zettel new --title "picom blur hides Steam's popup menus" \
  --description "Steam's menus are override-redirect windows; excluding them by class_g fixed it" \
  --tag problem --tag fact --tag done <<'NOTE'
What happened or what is true, why, and the outcome. See [[20261203T155100123Z]]. #picom
NOTE
```

In PowerShell, write the body to a temporary UTF-8 file outside the repository and pass `--file <path>`, because piping can corrupt non-ASCII text.

The command prints the note's path, then the project it went to and why, then any warnings. When `ZETTEL_HOME` lists several archives, it first prints an `archive:` line with the archive it used and why. It saves, commits and syncs; if syncing fails, the note is safe and a later sync sends it.

- Write for an agent with no access to this conversation: name the project, paths, versions and reasons.
- Record activity (what was done, decided, found) and knowledge (what is reusable). Write two linked notes when each has value alone.
- Leave out passwords, tokens, keys and other secrets. Redaction is only a backstop.

## Title and description

`--title` is a short, specific statement of the note's point: the decision, finding, problem, question or state, never only its topic. `--description` is a one-line summary of the note, with the cause, outcome or context the title leaves out. Keep titles under 80 characters and descriptions under 200.

| Tag | Weak title | Good title |
|---|---|---|
| decision | Branch naming | Keep `master` as the default branch in chrisfls repos |
| fact | picom notes | picom blur hides Steam's popup menus |
| problem | Steam icons | Steam Twill icons vanish after a Steam client update |
| procedure | Steam cache | Clear Steam's icon cache after a client update |
| waiting | Worktrees | Should a note record which worktree it came from? |
| ongoing | Session notes | Steam Twill sidebar done; panel theming next |

## Tags, hashtags, links and metadata

```
Tag (--tag, required, fixed set). A kind says what the note states. A stage says where
the work it tracks stands. A note holds one or more kinds and at most one stage; a stage alone is valid.
  Kinds:
    decision   a choice made, by whom, and why   problem    a failure and its symptom
    fact       what is true, found or stated,    procedure  ordered steps to run again
               with its source
  Stages:
    ongoing    work underway, the next step is   waiting    work that needs an answer, an approval
               the agent's                                  or an unblock: name what it waits on
    done       work finished                     dropped    work cancelled or superseded
  A fixed bug is problem + fact + done.
  Close work by editing the same note: replace its stage tag, add one outcome line, and run
  `zettel sync`. Write a linked note only when the answer is itself a decision or a fact, and
  add the link to the old note in the same turn.
Hashtag (#word in the body) says what the note is about: a subject you would search by.
  Reuse the hashtags `zettel where` lists. Pass the set's names with --tag, not as hashtags.
Wikilink points at one specific note or topic: [[<id>]] or [[topic-name]].
  Write the bare ID; zettel adds the note's title as the link text.
Metadata (--meta key=value) is a fact with a value you would filter on: ticket=42.
  If it has no value, it is a hashtag. Reuse the keys `zettel where` lists.
To correct a note, edit its file and run `zettel sync`. Do not write a second note.
```

Use hashtags, wikilinks and `--meta` wherever they help; no names are prescribed. When `zettel where` prints lint rules, such as allowed hashtags, follow them.

Link notes by bare ID and topics by name, or by the full path from the archive root, such as `[[desktop/topics/picom]]`, when a name is not unique. Write no link text for notes: `sync` sets it to the note's title and replaces any other.

## Projects and filing

A note goes to the project the current folder resolves to. Pass `--project <name>` only when the note belongs to another existing project, or the user names one; `inbox` is always valid. Never invent a project name.

When `ZETTEL_HOME` lists several archives, the note goes to the archive this folder resolves to. Pass `--archive <name>` only when the user names an archive. With `--archive`, `--project` names a project of that archive.

When `zettel new` or `zettel file` refuses, show the error to the user and do not work around it. If two archives claim this repository or folder, retry with `--archive` only after the user names one.

When `zettel new` or `zettel where` suggests filing this repository or folder, show the suggestion to the user. Run the `zettel file …` command it gives only after they agree, or `zettel file inbox` when they want it left unfiled.

## Summaries

When a command says summaries are due, run `zettel summarize`, in the background where you can. It calls a model for each finished day, month and year that changed. If it fails, mention it and move on; the next run retries.

## Topics

Files in a project's `topics/` belong to the user. Link to them, but never create, rename, reorganize or edit them. If a subject keeps coming up and has no topic, suggest one to the user.

## If `zettel` fails

If the command is missing, tell the user once and carry on with the task. Do not install it without being asked.
