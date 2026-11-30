# Migrations (golang-migrate) — Decision

## When to Use This Reference

- Trigger: adding a new GORM entity, or changing an existing entity's schema (columns, indexes, constraints).
- Use before adding/editing any file in `models/`, and before adding rows in `seeder/`.

## Decision

- Tool: **golang-migrate**. Every schema change is a pair of files in `migrations/`:
  `{version}_{name}.up.sql` and `{version}_{name}.down.sql`.
- `{version}` — match whatever numbering the existing `migrations/` folder already uses (sequential `000001`, or unix-timestamp style). If the folder is empty, use `YYYYMMDDHHMMSS`.
- `down.sql` must be the exact inverse of `up.sql` (drop what was created, restore what was dropped/altered) — never ship an `up` without a working `down`.
- `models/{entity}.go` GORM struct fields must match the migration's column definitions exactly — **the migration is the source of truth for schema**, the GORM struct mirrors it. This project is migration-file-driven, not `AutoMigrate`-driven; don't rely on `db.AutoMigrate(...)` to create/alter tables.

## Rules & Constraints

- Never edit an already-applied migration file — write a new migration to alter it further. An applied migration is history that may already be running in a shared environment (dev/staging/prod); editing it retroactively desyncs environments. Per the project's irreversibility gate, this needs explicit confirmation if ever proposed.
- `seeder/` data is written against the schema produced by migrations, and only runs after migrations — it's not a substitute for a migration and shouldn't create/alter schema itself.
- If a `models/view/` struct is being added, confirm the underlying DB view already exists via a migration before adding the Go struct for it — don't model a view that isn't defined anywhere.
