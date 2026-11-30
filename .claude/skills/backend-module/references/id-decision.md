# Model ID Convention — Decision

## When to Use This Reference

- Trigger: adding any new GORM entity in `models/`, or any field/route/DTO that carries an entity identifier.
- Use before defining a model struct's primary key, and before choosing what identifier a `requestForm`/`responseForm` exposes.

## Decision

Every entity carries **two identifiers**:

1. **Internal PK** — auto-increment integer, `gorm:"primaryKey"`. Used for joins, foreign keys, and internal queries only. **Never** exposed in a `responseForm`, a URL/route param, or a log line visible to clients.
   ```go
   ID uint `gorm:"primaryKey"`
   ```
2. **Public ID** — ULID (string), unique-indexed. This is what `responseForm`, route params, and cross-service references use.
   ```go
   PublicID string `gorm:"uniqueIndex;size:26"` // or {Entity}ID, match project naming once first model sets it
   ```

- Inbound identifiers in `requestForm` (URL params, foreign references from a client) are public ULIDs — handler/repository translate public ID → internal PK when querying. Never accept a raw internal PK from a request.
- `responseForm` never includes the internal integer PK field.
- FK columns *between models* use the internal int PK (for join performance/index size) — the ULID is presentation-layer only, not used for joins.

## Rules & Constraints

- Don't expose the auto-increment PK in any JSON response, log line reachable by a client, or URL — that's the entire reason for the split (sequential IDs leak record counts / are guessable).
- Pick one ULID library and use it consistently across every model — check what's already an accepted dependency before introducing a second ULID/UUID library.
- The first model added in the project sets the public-ID field naming convention (`PublicID` vs `{Entity}ID` etc.) — match it in every model after, don't mix conventions.
