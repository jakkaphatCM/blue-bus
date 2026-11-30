# Response & Error Convention — Decision

## When to Use This Reference

- Trigger: any handler returning data or an error to the client.
- Use before writing a handler's return path — this is a default convention; confirm against `shared/response`/`shared/error` if either already has an established shape in the project, and treat that existing code as authoritative over this doc.

## Decision (default)

- `shared/response/` provides a single success-envelope helper, e.g. `response.Success(c *gin.Context, status int, message string, data any)` — every handler uses it instead of raw `c.JSON(...)`.
- `shared/error/` provides a custom error type, e.g. `error.AppError{Code, Message, HTTPStatus, Err}`, with constructors per class (`NotFound`, `BadRequest`, `Unauthorized`, `Conflict`, `Internal`, ...). `usecase`/`repository` return these (or wrap lower errors into them) instead of raw `errors.New`/`fmt.Errorf` for anything that surfaces back to the handler.
- Handler's job on error: pass it to a single shared error-writer, e.g. `response.Error(c, err)`, which type-switches on `AppError` to pick the HTTP status + envelope shape. Handlers don't hand-roll status codes inline.

## Rules & Constraints

- Don't return raw `c.JSON(...)` from a handler, for success or error — always go through `shared/response` so the envelope shape is consistent across every endpoint.
- Errors from `usecase`/`repository` that aren't already an `AppError` get wrapped once, at the boundary that first has enough context to classify them (usually `usecase`) — don't let raw driver/DB errors (e.g. `gorm.ErrRecordNotFound`) leak to the handler unclassified.
- This doc describes a default, not a confirmed spec — if `shared/response` or `shared/error` already has real code, match its actual function/type names instead of the illustrative ones here, and flag the mismatch rather than silently diverging.
