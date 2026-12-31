# Design

## Context

See proposal.md for the motivation. The code this builds on:

- `scope.create` (`cmd/zettel/archive.go:120`) already takes the note's time and moves to the next free millisecond. `newNote` always passes `time.Now()` and takes `repo` from the current folder.
- `summarizer` (`cmd/zettel/summary.go`) already runs a command with the prompt on stdin, in an empty folder, with a timeout. `parseReply` checks the reply's form.
- `scope.stale` compares a summary's list of notes with the notes there are, so a note added to a past day makes that day's summary due again without new code.
- `syncLocked` (`cmd/zettel/git.go`) commits and stops when the archive has no `origin`, so an archive that stays on one computer needs nothing new.
- `resolve` (`cmd/zettel/project.go`) picks the archive and project from a repository.

Measured on 2026-12-30 on one account:

| What | Result |
|---|---|
| One day of GitHub activity | 24 requests, 17 s, one request at a time |
| One week of GitHub activity | 88 requests, 68 s |
| Five GitHub searches at once | refused, HTTP 403, secondary rate limit |
| List and export 377 Amp threads, 8 at a time | about 45 s |
| Text of people and agent in one day of Amp | 14,000 to 113,000 characters over seven days |
| Longest thread text in seven days | 10,684 characters |

## Goals / Non-Goals

**Goals:**
- No path from an orb to the archive. The computer starts every transfer.
- Nothing is lost while the computer is off, for as long as GitHub and Amp keep the activity.
- One small file per source, so that another source can be added without touching the rest.

**Non-Goals:**
- Replacing the notes that agents write. A backfilled note sees the activity and often not the reason behind it.
- A scheduler. The user runs the command daily with the system's own.
- Reading Claude Code or Codex sessions. Those agents run where the archive is and write their own notes.
- Sending notes to an orb.
- Removing `ZETTEL_REMOTE_URL` or `ZETTEL_REQUIRE_PUSH`, which serve any machine whose disk can disappear.

## Decisions

### Read from the computer, give orbs nothing

- Alternative: a write-only tool in the orb that puts the note in the thread, for the computer to import. The agent that did the work would decide the note. But the note would be readable by whoever gets access to the thread later, and anyone who can prompt the agent could dictate one. The user rejected it.
- Alternative: keep the plugin for private threads only. A private thread can be shared later, with the clone already in the orb.

### One prompt per archive and day

The run groups activity by archive and UTC day, because the notes of a day and its summary are by UTC day too. The prompt holds the day's activity, each item with a short key, its kind, URL, time and text, and then the title and description of every note the archive has for that day. The reply is a JSON array of notes: `source` (the item's key), `title`, `description`, `tags` and `body`. An empty array means that nothing is missing.

- `source` maps back to the item, which gives time, repository, URL and `shared`. The model cannot invent them.
- Giving the model existing notes covers every harness, because no agent has to mark its notes with a thread ID.
- Only titles and descriptions go in, not bodies, to keep the prompt small and the archive out of a prompt that also holds other people's text.
- A prompt over 300,000 characters is split by item into several calls. A single longer item keeps its first and last 150,000 characters.
- Alternative: one call per thread or pull request. Work often spans a thread and its pull request, and the model would write it twice.

### Default command

`claude -p --safe-mode --tools "" --no-session-persistence --model sonnet`. Summaries use Haiku, but an earlier import had wrong or incomplete drafts from Haiku, and a wrong note costs more than a dull summary. Task 3.3 compares the two before the default is fixed.

### GitHub reader

Runs `gh api`, one request at a time. The search's `updated:` finds more than what happened in the window, so the reader compares each item's own dates. Commits come from the repository's activity list, which has the time of the push, because a commit's own date can be older than the last run. Title and body go into the prompt, and the user's own review text. Diffs and other people's comments do not.

### Amp reader

Runs `amp threads list --include-archived --json`, in pages of 100, then `amp threads export` for threads updated since the position, four at a time. It keeps `text` blocks of messages whose `createdAt` is past the position. The repository comes from the export's first tree. `shared` is true when `visibility` is not `private` or `multiplayerExpiresAt` is set.

The export is not a documented format. The reader fails with the missing field's name when `messages`, `createdAt`, `visibility` or `role` is absent, so that a change in Amp stops the source instead of dropping activity in silence.

### Position

`.git/zettel/backfill.json` holds a time per source. It lives beside the index, so it is never committed. When it is lost, the next run covers 24 hours, and `--since` covers more. A day that is written again gets no duplicates, because an item whose URL is already in some note's `metadata.backfill`, and that has nothing after that note's time, is dropped before the prompt.

A run holds the archive's lock only while it writes, never while the model runs, as `summarize` does. A second `backfill` on the same archive stops with a message.

## Risks / Trade-offs

- [A person who can write in a thread puts words in the user's mouth] → The note is marked as a report, `shared` marks threads others could write in, and the prompt never credits those to the user. A thread that was shared and closed again before the run looks private.
- [The model invents or misreads] → Each note links its source, and only text that was in the activity goes in. The comparison in task 3.3 counts wrong notes.
- [Activity text passes through the model's provider] → The same holds for `summarize` today. The README says so, and `command` can name another model.
- [A deleted thread or a rewritten branch is gone before the run] → Run daily. Nothing else can recover it.
- [Threads started by someone else are not in the user's list] → Their pull requests still are.

## Migration Plan

1. Release 0.8.0.
2. On the computer that runs it, add `[backfill]` to the archive's `zettel.local.toml`, run `zettel backfill --dry-run`, read the notes, then schedule `zettel backfill && zettel summarize` daily.
3. Delete `zettelkasten/` from the Amp User Plugins repository, and the two skills from User Skills, where they are still there.

Rollback: remove the `[backfill]` table. `zettel find --meta backfill` lists what it wrote.
