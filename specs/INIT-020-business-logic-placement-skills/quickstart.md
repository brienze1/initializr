# Quickstart: validating INIT-020

Prerequisites: Go toolchain, `make`, a clean checkout of branch `init-020`.

1. **Skills are synced**: `make sync-skills && git diff --exit-code .claude/skills` shows no change after the
   template edits have been synced.
2. **Skill and command text** (contract: [contracts/skill-text.md](contracts/skill-text.md)):
   `make bdd TAG=@business_logic_rules` is green.
3. **Shipped code complies**: `make bdd TAG=@persistence_compliance` is green.
4. **No vendor leaks into core skills**: `make bdd TAG=@vendor_neutrality` is green.
5. **Drift and golden**: `make bdd TAG=@skill_drift` and `make bdd TAG=@golden` are green.
   - The golden checksums were regenerated from
     `initializr new go --name orders --module github.com/acme/orders --dir out` with
     `find . -type f ! -path ./go.mod ! -path ./go.sum | LC_ALL=C sort | xargs shasum -a 256`.
   - Exactly six lines changed: the four core skills, `refactor-diff.md` and `pkg/http/client.go`.
   - `default.files` is unchanged.
6. **Generated repositories stay green**: `make bdd` runs `@gate`. Among others it covers postgres, mysql and redis,
   which run the new generated `@persistence_update` scenario. `make gate-full` also covers worker+redis
   (`job_lock.go`) and gin.
7. **Final**: `make validate` is green.

Manual check (optional): generate `--with postgres` and read `.claude/skills/persistence.md` Anti-Pattern 3 and
`.claude/skills/models.md`. The GOOD example has the entity change itself, there is no `Scopes(`, and the
transaction/locking how-to is present.
