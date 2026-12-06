## Decisions

- **Skills at the root, not generated.** Every harness we target reads `skills/<name>/SKILL.md` from a plugin root, so a single tracked copy serves all three. Rulesync output would only add a generate step and a diff check.
  - Rejected: keep generating into `plugin/`, which still leaves Codex and Amp unserved.
- **Amp via `amp skill add`.** Amp installs skills straight from a GitHub repository into `~/.config/agents/skills/`. git-multistage needs a JS plugin only for its hooks, and we have none.
- **`.rulesync/` for contributors only.** Deployed with rulesync-deploy, written to `.git/info/exclude` so each machine's agent list never touches `.gitignore`. This follows git-multistage's archived `migrate-to-rulesync-deploy` design.
  - The OpenSpec skill ref is pinned to mise's `openspec` version (2.2.0 → `v2.2.0`).
- **One version.** `cmd/zettel/main.go`, both plugin manifests and the marketplace entry carry the same version, checked by a Go test.

## Risks

- Codex's plugin format may reject a manifest without hooks. Mitigation: validate with `codex plugin marketplace add ./` on the dev machine before committing.
- Amp's `skill add` may want skills in a different folder. Mitigation: try it on a scratch install; if it fails, fall back to `.agents/skills/`.
