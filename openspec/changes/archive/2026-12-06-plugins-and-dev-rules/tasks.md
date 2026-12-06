## 1. Plugin layout

- [x] 1.1 Move `.rulesync/skills/zettel-*` to `skills/` and drop their `targets` key; delete `plugin/` and `codex/`
- [x] 1.2 Root `.claude-plugin/plugin.json` and `marketplace.json` (source `./`), with the new description, homepage, repository, license and keywords
- [x] 1.3 `.codex-plugin/plugin.json` with `skills: ./skills/` and `interface`, plus `.agents/plugins/marketplace.json`
- [x] 1.4 A Go test that every manifest names the version in `main.go`; validate with `claude plugin validate .`
- [x] 1.5 Release workflow: drop the Codex zip

## 2. Contributor setup

- [x] 2.1 `rulesync.jsonc` with the OpenSpec (`v2.2.0`) and Go skill sources, features rules, skills and subagents, `gitignoreDestination: gitexclude`
- [x] 2.2 `.rulesync/rules/overview.md` (root, all targets): OpenSpec workflow, git multistage, specs over docs, README scope
- [x] 2.3 `openspec/config.yaml` context and rules; `.gitignore` `!/openspec/**/design.md`
- [x] 2.4 mise: drop `npm:rulesync` and the `generate` task, have `check` run `claude plugin validate .` through `npx`
- [x] 2.5 Run `npx --yes rulesync-deploy`, check `git ls-files -ci --exclude-standard` is empty, and commit `rulesync.lock`

## 3. Docs and verify

- [x] 3.1 README: description, install for Claude Code, Codex and Amp, and a Contributing section with rulesync-deploy
- [x] 3.2 Install the Claude Code and Codex plugins on this machine and confirm both skills load (Amp is not installed here; untested)
- [x] 3.3 `mise run check` green on Windows and klap0-devuan
