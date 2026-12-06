## Why

The plugin layout grew from one Claude Code plugin: `plugin/` and `codex/` are Rulesync output, Codex users unpack a zip by hand, and Amp has no install at all. `.rulesync/` holds the product skills, so it can't also hold the rules and skills for working on this repository. git-multistage, compute-lease and rulesync-deploy already use a better layout, and this project should follow it.

## What Changes

- **BREAKING** The product skills move to `skills/zettel-write/` and `skills/zettel-search/`, tracked and hand-written. `plugin/`, `codex/` and the `generate` task go away, and so does the Codex skills zip in releases.
- Root manifests install the plugin from `chrisfls/agent-zettelkasten`, with one version:
  - Claude Code: `.claude-plugin/plugin.json` and `marketplace.json`, with source `./`;
  - Codex: `.codex-plugin/plugin.json` and `.agents/plugins/marketplace.json`;
  - Amp: `amp skill add chrisfls/agent-zettelkasten`, which reads `skills/`. Amp needs no hooks here, so there's no JavaScript plugin.
- The description everywhere becomes "Git-synced Markdown Zettelkasten for coding agents".
- `.rulesync/` becomes this repository's own agent setup:
  - `rules/overview.md` states the OpenSpec workflow, the git-multistage commits and the README scope;
  - `rulesync.jsonc` pulls the OpenSpec skills at the ref matching mise's `openspec`, plus samber's Go skills, with `gitignoreDestination: gitexclude`.
  - Contributors run `npx --yes rulesync-deploy`; nothing generated is tracked.
- `openspec/config.yaml` gets context and rules. `.gitignore` keeps `!/openspec/**/design.md`.
- mise drops `npm:rulesync` and runs `claude plugin validate` through `npx`, since mise installs the npm package without its native binary.

## Impact

- Users of the old marketplace entry (source `./plugin`) reinstall once; the name `zettelkasten@agent-zettelkasten` stays.
- The capability is renamed in the spec: `agent-plugin` covers all three harnesses.
- Out of scope: other harnesses (Cursor, Gemini and so on), and hooks.
