---
name: deploy
description: "Trigger: despliega, deploy, preprod, prod, producción, rollback, sube a preprod. Deploy familista from this session via sumi-panel git-first flow."
license: Apache-2.0
metadata:
  author: "alvaroofernaandez"
  version: "1.0"
---

## Activation Contract

Load when the owner asks to deploy familista to preprod or prod, to check what runs there, or to roll back.

## Hard Rules

- Git is the source of truth: the tag lives in `sumi-panel/projects/familista/project.yml` (`envs.<env>.tag`). Never edit `.env`/compose on the VPS, never `docker` by hand.
- Run `assets/deploy.sh`; it works in its own sumi-panel worktree. Never switch branches in `~/Proyectos/sumi-panel` (the panel session uses it).
- The owner's request naming the env authorizes that run: SSH/Ansible to `alvaro@100.82.153.13` (Tailscale) with the owner's local SSH key. Nothing else remote.
- Prod only when the owner says "prod" in this request; never as a follow-up of a preprod deploy.
- Never read, print or touch secrets (OpenBao `secret/projects/familista/*`, `.env`). `PRUEBAS=true` exists only in preprod.
- Push familista `main` before deploying; CI publishes `:sha-<7>`.

## Decision Gates

| Situation | Action |
|---|---|
| Deploy | `bash .claude/skills/deploy/assets/deploy.sh <env> [sha7]` |
| Git tag already equals sha | script skips the PR, still runs Ansible |
| Tailscale down | rerun Ansible with `-e ansible_host=194.163.135.177` |
| Rollback | PR setting `tag:` to the previous sha, i.e. `deploy.sh <env> <old-sha7>` |
| Emergency rollback | `cd ~/Proyectos/sumi-panel/ansible && ansible vps -b -m shell -a "sumi-project rollback familista <env>"`, then `bin/project-sync familista` + PR in sumi-panel (else drift blocks next deploy) |
| Ansible `sumi-project` task fails | read `sumi-project: docker compose <step> failed: <stderr>` in the task stderr; rerun the script once only if it is a transient pull/extract error (registry timeout, containerd snapshot/extract); otherwise stop and investigate |
| `failed>0` or health not `ok 200` | stop, show output, propose rollback |

## Execution Steps

1. `git push origin main` if HEAD is unpushed.
2. Run the script (background; it waits for GHCR and PR checks).
3. Read PLAY RECAP (`failed=0`) and step 6: `health ok 200` (`GET /health`, same in coming-soon mode), manifest `tag` = `sha-<7>`.
4. Prod public check: `curl -sI https://familista.alvarofernandez.dev/` → 302 to `/entrar`. With `PROXIMAMENTE` on prod: `curl -s https://familista.alvarofernandez.dev/` is 200 and contains "Próximamente", and `curl -s -o /dev/null -w '%{http_code}' https://familista.alvarofernandez.dev/api/auth/config` is 404. Preprod is behind Cloudflare Access; use loopback only.

## Output Contract

Return env, sha, sumi-panel PR number, RECAP result, health result. On failure: the failing step and its output, no retry without the owner.

## References

- `assets/deploy.sh` — full deploy flow (GHCR wait, tag PR, squash merge, Ansible check/apply, health).
- `~/Proyectos/sumi-panel/ansible/inventory.ini` — host inventory.
