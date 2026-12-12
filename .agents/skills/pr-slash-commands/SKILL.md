---
name: pr-slash-commands
description: How the fin PR slash commands /try and /revert deploy a PR to production and roll it back, including migrations. Use when changing slash.yaml, try-command.yml, revert-command.yml, src/try or src/revert, or when running /try or /revert on a PR.
---

# PR slash commands

`slash.yaml` uses `tahminator/pipeline/actions/commands`, which checks that the commenter has write access and dispatches `try-command.yml` or `revert-command.yml` on the PR head ref. Both share the `deploy-production` concurrency group with CD and report through a PR comment and a status check on the PR head.

- `/try` (`src/try`): waits for the PR's `staging-<short>` image, reads the production tag from `k8s-personal`, then applies pending migrations from the PR branch to production with `just migrate` (up only, never down), then deploys the staging image with the `deploy` mechanism. The workflow installs just and golang-migrate in setup (`INSTALL_JUST: true`, `INSTALL_MIGRATE: "true"`) and passes `DATABASE_URL: ${{ secrets.PRODUCTION_MIGRATION_DATABASE_URL }}` to the script step. Migrations run only once the image exists, so a missing image never migrates production. The script reads `migrate version` before and after and reports, for example, `Migrated production from version 8 to version 13` or `No pending migrations (version 8)`. A dirty database or a failed migration fails `/try` without deploying; the PR comment and status check point to the run logs and never include raw migrate output.
- `/revert` (`src/revert`): restores the image and database state from before the PR's `/try`, as long as production still runs the tried image and the production database is still at the schema version recorded after `/try`. It first checks that the database is clean and has not advanced, rolls migrations down to the recorded pre-`/try` version, verifies the resulting version, then deploys the restored image. A dirty or changed database or a failed rollback fails without deploying.

Source of truth: [agents/plan/init.md §12.11](../../../agents/plan/init.md). Update both together when behavior changes.
