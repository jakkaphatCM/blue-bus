# API Docs (swaggo + Scalar) — Decision

## When to Use This Reference

- Trigger: adding or changing any exported route (`routers/` + `internal/handler/`).
- Use before considering a new/changed endpoint done.

## Decision

- **Spec generation**: Swagger 2.0, generated via swaggo (`swag init`) from annotations on the **handler method** (`// @Summary`, `@Description`, `@Tags`, `@Router`, `@Param`, `@Success`, `@Failure`, etc.) — annotate the handler function, not the router file.
- **Generated output** lives in `docs/` (`docs.go`, `swagger.json`, `swagger.yaml`) — this is generated code, don't hand-edit it. Re-run `swag init` after annotation changes.
- **UI**: Scalar, served as a template (not swaggo's bundled swagger-ui) — the Scalar HTML template lives in `docs/` alongside the generated spec, registered as a route that serves the templated page pointing at the generated spec JSON.
- **Default serve path**: `/api/docs`. Route registration for the docs UI is app-level (registered once alongside router bootstrap), not duplicated per feature.

## Rules & Constraints

- Every new public route needs swaggo annotations before it's considered complete — an undocumented route is a gap to flag, not silently skip.
- Don't hand-edit `docs/swagger.json` or `docs/swagger.yaml` — they're regenerated output; fix the source annotation on the handler and re-run `swag init` instead.
- If `/api/docs` needs to change path or be disabled in a given environment, that's a config concern (`infrastructure/config`), not a hardcoded value in the docs route.
