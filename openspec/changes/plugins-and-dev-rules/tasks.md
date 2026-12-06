## 1. Plugin layout

- [ ] 1.1 Move `.rulesync/skills/zettel-*` to `skills/` and drop their `targets` key; delete `plugin/` and `codex/`
- [ ] 1.2 Root `.claude-plugin/plugin.json` and `marketplace.json` (source `./`), with the new description, homepage, repository, license and keywords
- [ ] 1.3 `.codex-plugin/plugin.json` with `skills: ./skills/` and `interface`, plus `.agents/plugins/marketplace.json`
- [ ] 1.4 A Go test that every manifest names the version in `main.go`; validate with `claude plugin validate .`
- [ ] 1.5 Release workflow: drop the Codex zip

## 2. Contributor setup

- [ ] 2.1 `rulesync.jsonc` with the OpenSpec (`v2.2.0`) and Go skill sources, features rules, skills and subagents, `gitignoreDestination: gitexclude`
- [ ] 2.2 `.rulesync/rules/overview.md` (root, all targets): OpenSpec workflow, git multistage, specs over docs, README scope
- [ ] 2.3 `openspec/config.yaml` context and rules; `.gitignore` `!/openspec/**/design.md`
- [ ] 2.4 mise: drop `npm:rulesync` and the `generate` task, add the Claude Code CLI, and have `check` run `claude plugin validate .`
- [ ] 2.5 Run `npx --yes rulesync-deploy`, check `git ls-files -ci --exclude-standard` is empty, and commit `rulesync.lock`

## 3. Docs and verify

- [ ] 3.1 README: description, install for Claude Code, Codex and Amp, and a Contributing section with rulesync-deploy
- [ ] 3.2 Install each plugin on this machine and confirm both skills load
- [ ] 3.3 `mise run check` green on Windows and klap0-devuan
