# Design

## Context

See proposal.md for the motivation. These facts shape the approach:

- `chrisfls/agent-zettelkasten` is private, so its release assets need GitHub credentials to download.
- Chris's orbs come from a self-hosted orb provider (`com.chrisfls.amp-orb-provider`, `~/.amp/orb/dispatch.sh`). It runs each orb as a `linux/arm64` Docker container in OrbStack on the Mac. The only binary an orb needs is `zettel_<ver>_linux_arm64`. Amp's built-in orbs may be `linux/amd64`, so the plugin picks the asset from the orb's OS and architecture.
- Amp sets `AMP_ORB=1` for processes in an orb. Amp writes the Workspace, Project and Personal Environment Variables from Amp settings to `~/.env` in the orb, and `~/.bashrc`, `~/.bash_profile` and `~/.profile` read that file.
- Chris's Amp runner is the Mac itself (`com.chrisfls.amp-runner`, runner ID `klap1-mac`, started by launchd). Its launch agent now sets `ZETTEL_HOME` to the Mac's archive, so runner threads use the Mac's setup.
- The orb probe of 2026-12-06 (`amp -ox`, threads `T-01a24ca0-c0d1-7360-b422-67df4f8e60dd` and `T-01a24ca4-6467-733e-be4e-3238cf24eca1`) found:
  - The orb is `Linux aarch64`, the user is `user` and `HOME` is `/home/user`.
  - The agent shell's `PATH` is `~/.amp/bin`, `/opt/git/bin`, `~/.local/bin`, `~/.nix-profile/bin`, then the system directories. `~/.local/bin` is on it but does not exist; only `~/.amp/bin`, which holds Amp's own `amp` and `gh`, is writable.
  - `git`, `tar`, `sha256sum`, `curl` and `bun` are installed. `zettel` and `claude` are not.
  - Git and `gh` get GitHub credentials from Amp (`amp git-credential-helper`), which hands out a short-lived token for the user's GitHub connection. Chris's Amp account has no GitHub connection yet, so `git ls-remote`, `git clone` and `git push --dry-run` of `chrisfls/zettelkasten` fail, and `gh release view` of `chrisfls/agent-zettelkasten` says the release is not found. `GH_TOKEN` and `GITHUB_TOKEN` are not set.
  - `echo <prompt> | amp -x -m low` prints the reply.
- Neither the Amp User Skills nor the User Plugins repository exists yet. `amp skill repositories --json` and `amp plugins repositories --json` print each one's `cloneURL`, `https://ampcode.com/git/@<user id>/-/skills` or `.../-/plugins`, and `exists`. A push to that URL creates the repository. Amp-hosted repositories use `main` (`git ls-remote --symref` of the workspace plugins repository). A User Skill sits at the repository root as `<name>/SKILL.md`, and a directory plugin as `<name>/index.ts`.
- `amp clone` adds Amp's credential helper to the global Git config unless it gets `--no-git-setup`. The Mac's global Git config has no credential helper.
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

`amp/zettelkasten/index.ts` is a directory plugin. It starts with `const VERSION = "<version>"`, and `TestVersionMatchesPlugins` reads that line with a regular expression. It registers one `session.start` handler, and only when `process.env.AMP_ORB === "1"`. `executor.kind` was the alternative, but the docs do not say what a runner reports, and a runner can be the Mac.

The handler is idempotent and awaits each step:

1. Install the binary into `amp.system.cacheDirectory/<VERSION>/` unless it is there. See "Getting the binary".
2. Write the wrapper (see "Settings reach the agent's shell").
3. Run `zettel where` through the wrapper. On a fresh orb, this clones the archive.
4. Read `git remote get-url origin`. Add it when it is missing. When it names another repository, notify the user and stop.
5. Run `zettel sync` through the wrapper, which pushes commits a resumed orb left behind. With strict push on, a failure exits nonzero, and the plugin notifies the user.

The plugin runs each command with `bash -c` in its own environment, which Amp's executor also gives the agent's shell. A login shell was the alternative, but Debian's `/etc/profile` resets `PATH` and would drop `~/.amp/bin`, where `gh` lives.

Failures go to `ctx.ui.notify` and the handler's logger. Every message passes through a function that strips `user:token@` from URLs and drops lines that name `~/.env`. The plugin never reads `~/.env`.

### Settings reach the agent's shell: a `zettel` wrapper

The plugin writes a POSIX `sh` script named `zettel` into `~/.local/bin`, creating the folder. The probe found it on the agent shell's `PATH` and empty; `~/.amp/bin` is writable too, but Amp owns it. The script sets defaults with `: "${ZETTEL_HOME:=$HOME/zettelkasten}"` and the same pattern for `ZETTEL_REMOTE_URL` (`https://github.com/chrisfls/zettelkasten.git`), `ZETTEL_REQUIRE_PUSH` (`1`) and `ZETTEL_SUMMARIZER`, exports them, and runs `exec <cache>/<VERSION>/zettel "$@"`. A value from Amp settings wins.

The alternatives:

- Setting `process.env` in the plugin. The docs do not say that a plugin's environment reaches the agent's shells, and the plugin probably runs in its own process. The orb test checks this, but the wrapper does not depend on it.
- Amp Personal Environment Variables only. They do reach the shells, but the user would have to set four values by hand, and the brief asks the plugin to set them.
- A config file that `zettel` reads. It adds a new input to the CLI on every platform for an orb-only need.

### Getting the binary

Chris chose `gh release download v<VERSION> -R chrisfls/agent-zettelkasten -p zettel_<VERSION>_<os>_<arch>.tar.gz -p checksums.txt`. The orb's `gh` gets its token from Amp's GitHub connection, so the token stays inside `gh`. A second download of the same version is skipped, and concurrent `session.start` handlers share one download. The plugin checks the SHA-256 against `checksums.txt` and extracts the archive with `tar`.

### Summarizer in orbs

The wrapper's default `ZETTEL_SUMMARIZER` is `amp -x` with the cheapest mode, for example `amp -x -m low`. `zettel summarize` already runs the summarizer in an empty folder with the prompt on stdin, and `amp -x` reads stdin and prints the last reply. The nested thread starts in the same orb and loads the plugin again. The bootstrap is idempotent, so it only runs `zettel sync`, and `summarize` holds no Git lock while the model runs. The orb probe confirms that `amp -x` works inside an orb.

### Release task: `mise run publish-amp`

The task is a `bash` script in `scripts/publish-amp.sh`, run by hand on the Mac after a release. It is not part of `check` or CI, so it does not need to run on Windows.

1. Read each repository's URL from `amp <skill|plugins> repositories --json`, start a Git repository in a temporary folder with `origin` at that URL and `credential.helper` set to `!amp git-credential-helper` in that repository only, and fetch `main` when the repository exists. The global Git config does not change. `AMP_USER_SKILLS_URL` and `AMP_USER_PLUGINS_URL` replace the URLs for tests.
2. Copy `skills/zettel-write` and `skills/zettel-search` to the repository root of User Skills, and `amp/zettelkasten` to `zettelkasten/` in User Plugins, deleting files in those folders that the source no longer has.
3. Stage only those paths. Stop if any other path is staged or changed.
4. Commit `zettelkasten v<VERSION>` when anything changed, and push to `main` without `--force`. A rejected push stops the task.

A GitHub Actions job was the alternative. It would need an Amp credential in the repository's secrets for a step that runs once per release.

### Release version

`v0.4.0` was tagged at `6b9b366` and released on 2026-12-06, before this change's commits, so this change releases `v0.5.0`, which Chris chose on 2026-12-06. The bump changes `version` in `cmd/zettel/main.go`, the three plugin manifests and `VERSION` in the Amp plugin together. The `v0.4.0` release closes task 11.3 of the archived `project-folders` change. The Amp release task runs after this change's tag.

## Risks / Trade-offs

- [`session.start` might not finish before the first tool call] → The orb test runs `amp -ox --plugin-ready-timeout 60` and checks the order in the thread. If the order is not kept, the first `zettel` call in a thread can still succeed, because the CLI clones on first use. Only the push of a resumed orb's leftover commits would wait for the next write.
- [The orb cannot reach `chrisfls/zettelkasten` or `chrisfls/agent-zettelkasten`] → The probe confirmed it: Chris's Amp account has no GitHub connection. Chris connects GitHub at `https://ampcode.com/settings/integrations` and installs the Amp app on `chrisfls` with both repositories. Amp's docs say GitHub needs no token in the orb and warn against Git credential entries for GitHub, so the README names only the GitHub connection.
- [Strict push turns a network blip into a failed command] → The note stays committed locally, and the next write or the next thread's bootstrap pushes it. The nonzero exit tells the agent that GitHub does not have it yet.
- [The nested `amp -x` summarizer costs a thread per summary] → It runs only when the agent runs `zettel summarize` in an orb. The cheapest mode keeps the cost low.
- [The self-hosted orb provider hung for 305 s on the OrbStack Docker engine during the probe] → This is outside this repository. The verification steps note it when they cannot start an orb.

## Migration Plan

Implement in task order. Rollback: delete `zettelkasten/` from the User Plugins repository and the two skill folders from the User Skills repository with a normal commit, and unset `ZETTEL_REMOTE_URL`. The Mac is unaffected either way.
