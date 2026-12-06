# Design

## Context

See proposal.md for the motivation. These facts shape the approach:

- `chrisfls/agent-zettelkasten` is private, so its release assets need GitHub credentials to download.
- Chris's orbs come from a self-hosted orb provider (`com.chrisfls.amp-orb-provider`, `~/.amp/orb/dispatch.sh`). It runs each orb as a `linux/arm64` Docker container in OrbStack on the Mac. The only binary an orb needs is `zettel_<ver>_linux_arm64`. Amp's built-in orbs may be `linux/amd64`, so the plugin picks the asset from the orb's OS and architecture.
- Amp sets `AMP_ORB=1` for processes in an orb. Amp writes the Workspace, Project and Personal Environment Variables from Amp settings to `~/.env` in the orb, and `~/.bashrc`, `~/.bash_profile` and `~/.profile` read that file.
- Chris's Amp runner is the Mac itself (`com.chrisfls.amp-runner`, runner ID `klap1-mac`, started by launchd). Its environment sets `PATH` with `~/.local/bin` but not `ZETTEL_HOME`. A runner thread that runs `zettel` today would create an empty archive in `~/Documents/zettelkasten`.
- The Amp User Skills repository does not exist yet (`amp clone user-skills` says so). The User Plugins repository exists and is empty. A User Skill sits at the repository root as `<name>/SKILL.md`.
- On the Mac, Amp uses the first skill with a given name, and the Claude Code plugin cache comes before the User Skills repository. The Mac keeps reading the cache copy, which is the same version.
- `initArchive(dir, remote)` in `cmd/zettel/git.go` already clones a remote into a missing or empty folder and sets `master` for an empty remote. Today only tests pass a remote.

## Goals / Non-Goals

**Goals:**
- A note written in an orb is on GitHub when its command exits zero.
- The Mac's behavior and defaults stay as they are.

**Non-Goals:**
- Preparing runners or Amp's Puck. The plugin does nothing outside an orb.
- Keeping an orb's archive in step while the thread runs. Writes sync on their own, and reads fetch as they do today.

## Decisions

### Clone on first use (`cmd/zettel/archive.go`)

`openUserArchive` passes `os.Getenv("ZETTEL_REMOTE_URL")` to `initArchive` when the archive has no `.git`. When the clone fails, `git clone` removes the folder it created, and the command returns the error, so no archive is left behind. The creation message names the remote when it cloned one.

The alternative was a separate `zettel clone` command. The plugin would then need one more step, and a note written before that step would land in an empty archive. Cloning on first use closes that gap for every caller.

### Strict push: `ZETTEL_REQUIRE_PUSH=1`

The name follows `<PROVIDER>_<THING>`, like the other `ZETTEL_` variables. One helper wraps the sync that write commands run after their local commit. It warns as it does today, and when the variable is `1` it also returns the error, so `main` exits 1 after the command printed its normal output. `syncLocked` returns an error for a missing `origin` only in that mode. Reads keep warning and exit zero, because a stale read loses nothing.

An environment variable beats a flag, because the agent runs `zettel` and would forget a flag. The wrapper sets the variable for the agent.

### Plugin layout and version

`amp/zettelkasten/index.ts` is a directory plugin. It starts with `const VERSION = "0.4.0"`, and `TestVersionMatchesPlugins` reads that line with a regular expression. It registers one `session.start` handler, and only when `process.env.AMP_ORB === "1"`. `executor.kind` was the alternative, but the docs do not say what a runner reports, and a runner can be the Mac.

The handler is idempotent and awaits each step:

1. Install the binary into `amp.system.cacheDirectory/<VERSION>/` unless it is there. See "Getting the binary".
2. Write the wrapper (see "Settings reach the agent's shell").
3. Run `zettel where` through the wrapper. On a fresh orb, this clones the archive.
4. Read `git remote get-url origin`. Add it when it is missing. When it names another repository, notify the user and stop.
5. Run `zettel sync` through the wrapper, which pushes commits a resumed orb left behind. With strict push on, a failure exits nonzero, and the plugin notifies the user.

Failures go to `ctx.ui.notify` and `amp.logger`. Every message passes through a function that strips `user:token@` from URLs and drops lines that name `~/.env`. The plugin never reads `~/.env`.

### Settings reach the agent's shell: a `zettel` wrapper

The plugin writes a POSIX `sh` script named `zettel` into a directory on the agent shell's `PATH`, which the orb probe identifies. The script sets defaults with `: "${ZETTEL_HOME:=$HOME/zettelkasten}"` and the same pattern for `ZETTEL_REQUIRE_PUSH` and `ZETTEL_SUMMARIZER`, exports them, and runs `exec <cache>/<VERSION>/zettel "$@"`. A value from Amp settings, which arrives through `~/.env`, wins.

The alternatives:

- Setting `process.env` in the plugin. The docs do not say that a plugin's environment reaches the agent's shells, and the plugin probably runs in its own process. The orb test checks this, but the wrapper does not depend on it.
- Amp Personal Environment Variables only. They do reach the shells, but the user would have to set four values by hand, and the brief asks the plugin to set them.
- A config file that `zettel` reads. It adds a new input to the CLI on every platform for an orb-only need.

### Getting the binary

Pending Chris's answer, because the repository is private. The recommended way is `gh release download v<VERSION> -R chrisfls/agent-zettelkasten -p zettel_<VERSION>_<os>_<arch>.tar.gz -p checksums.txt`, if the orb's `gh` is signed in through Amp's GitHub connection. The token then stays inside `gh`. The plugin checks the SHA-256 against `checksums.txt` and extracts the archive with `tar`.

### Summarizer in orbs

The wrapper's default `ZETTEL_SUMMARIZER` is `amp -x` with the cheapest mode, for example `amp -x -m low`. `zettel summarize` already runs the summarizer in an empty folder with the prompt on stdin, and `amp -x` reads stdin and prints the last reply. The nested thread starts in the same orb and loads the plugin again. The bootstrap is idempotent, so it only runs `zettel sync`, and `summarize` holds no Git lock while the model runs. The orb probe confirms that `amp -x` works inside an orb.

### Release task: `mise run publish-amp`

The task is a `bash` script in `scripts/publish-amp.sh`, run by hand on the Mac after a release. It is not part of `check` or CI, so it does not need to run on Windows.

1. Clone each repository with `amp clone` into a temporary folder. When the User Skills repository does not exist yet, start an empty repository with `origin` at its URL.
2. Copy `skills/zettel-write` and `skills/zettel-search` to the repository root of User Skills, and `amp/zettelkasten` to `zettelkasten/` in User Plugins, deleting files in those folders that the source no longer has.
3. Stage only those paths. Stop if any other path is staged or changed.
4. Commit `zettelkasten v<VERSION>` when anything changed, and run `git push` without `--force`. A rejected push stops the task.

A GitHub Actions job was the alternative. It would need an Amp credential in the repository's secrets for a step that runs once per release.

### Release v0.4.0

The archived `project-folders` change left its task 11.3, "Tag v0.4.0", open. This tag covers it, and the Amp release task runs after it.

## Risks / Trade-offs

- [`session.start` might not finish before the first tool call] → The orb test runs `amp -ox --plugin-ready-timeout 60` and checks the order in the thread. If the order is not kept, the first `zettel` call in a thread can still succeed, because the CLI clones on first use. Only the push of a resumed orb's leftover commits would wait for the next write.
- [The orb cannot push to `chrisfls/zettelkasten`] → The orb probe tests `git push --dry-run`. If it fails, the Amp GitHub app must be given that repository, or the user adds a token as an Amp personal secret, and the README says so.
- [Strict push turns a network blip into a failed command] → The note stays committed locally, and the next write or the next thread's bootstrap pushes it. The nonzero exit tells the agent that GitHub does not have it yet.
- [The nested `amp -x` summarizer costs a thread per summary] → It runs only when the agent runs `zettel summarize` in an orb. The cheapest mode keeps the cost low.
- [The self-hosted orb provider hung for 305 s on the OrbStack Docker engine during the probe] → This is outside this repository. The verification steps note it when they cannot start an orb.

## Migration Plan

Implement in task order. Rollback: delete `zettelkasten/` from the User Plugins repository and the two skill folders from the User Skills repository with a normal commit, and unset `ZETTEL_REMOTE_URL`. The Mac is unaffected either way.
