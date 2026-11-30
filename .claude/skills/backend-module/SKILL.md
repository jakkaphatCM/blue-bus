---
name: backend-module
description: Enforces deeploy-lab Go backend layered structure (cobra + fx + gin + gorm + swaggo) whenever planning or adding a module, feature, route, handler, usecase, repository, or model on the backend service. Use when the user says "add a module", "new feature", "scaffold a feature", "add an endpoint/handler/usecase/repository", or asks where a new backend file should go.
license: MIT
metadata:
  author: deeploy-lab
---

# Deeploy Lab Backend Module

## When to Use This Skill

- Trigger: planning or adding a module/feature/route/handler/usecase/repository/model on the backend service.
- Trigger keywords: "add module", "new feature", "scaffold feature", "add endpoint", "add handler", "add usecase", "add repository", "add model", "where does this file go".
- Use before creating any file under `routers/`, `internal/`, `models/`, `shared/`, `third-party/`, or `infrastructure/`.

## Structure (authoritative)

Everything lives at the module root — no `src/` wrapper directory. This matters, not just style: Go's `internal/` visibility rule only allows import by packages rooted at `internal/`'s parent directory. If `cmd/app` and `internal/` aren't both directly under the module root (e.g. `internal/` nested inside a `src/` that `cmd/` sits outside of), `cmd/app` cannot legally import `internal/handler`, `internal/usecase`, etc., and the wiring in `serve.go` fails to compile. Keep `cmd/` and every layer below as direct siblings at the repo root.

```
cmd/
└── app/
    ├── main.go                      # entry point — cobra root command, calls Execute()
    └── serve.go                     # cobra "{bin_name} serve" subcommand — builds fx.New(...) inline,
                                      #   fx.Provide for every handler/usecase-impl/repository-impl/
                                      #   third-party-impl constructor + gin engine, fx.Invoke to
                                      #   register routers and start the HTTP server. Wiring lives here,
                                      #   in the entrypoint.
routers/                             # route-level API endpoint composition
│                                    #   one file per feature, defines route groups
│
internal/
├── domain/                          # request/response DTOs per feature
│   ├── requestForm/                 #   inbound request structs
│   └── responseForm/                #   outbound response structs
│
├── handler/                         # HTTP handlers — request parsing, validation,
│                                    #   calls usecase, writes response
│
├── usecase/                         # business logic layer per feature
│                                    #   paired .usecase.go (interface) + .implem.go (impl)
│
└── repository/                      # data access layer per entity
                                     #   paired .repository.go (interface) + .implem.go (impl)

models/                              # GORM entity models, flat + composeModel/ + view/

shared/                              # cross-cutting shared code, flat subdirs
├── constants/                       #   app-wide constants
├── enums/                           #   typed enumerations
├── error/                           #   custom error types
├── logger/                          #   logging
├── middlewares/                     #   HTTP middleware
├── response/                        #   standardized response helpers
└── utils/                           #   JWT, pagination, hashing, validation, string, JSON, etc.

third-party/                         # shared external API integrations
│                                    #   paired interface + implem (AWS S3, mail, REST client)
│
infrastructure/                      # app bootstrap
├── config/                          #   env / config loader
├── database/                        #   DB connection & migration runner
└── httpserver/                      #   gin engine construction + middleware wiring

docs/                                # Swagger 2.0 spec (swaggo-generated) + Scalar UI template,
│                                    #   served at /api/docs by default
migrations/                          # golang-migrate up/down pairs
seeder/                              # DB seed data
```

Pattern: Clean architecture, feature-oriented verticals — `router → handler → usecase (interface/impl) → repository (interface/impl) → GORM model` — with domain DTOs kept separate from persistence models. Shared concerns (`shared/`, `third-party/`) are flat and singleton; no feature-local duplication of cross-cutting code. All fx wiring is centralized in `cmd/app`, the entrypoint.

## Step-by-Step Instructions

0. **Wiring a new constructor (handler/usecase-impl/repository-impl/third-party-impl)?** Check `references/dependency-injection-decision.md` first — every new constructor gets one `fx.Provide(...)` entry added in `cmd/app/serve.go`, the entrypoint. Nothing self-registers.
0. **Adding a new GORM entity?** Check `references/id-decision.md` first — every model needs both an internal auto-increment PK and a public-facing ULID, before the struct lands in `models/`.
0. **Changing schema (new/altered table)?** Check `references/migration-decision.md` first — golang-migrate up/down pair required before `models/` reflects the change.
0. **Adding or changing an exported route?** Check `references/api-docs-decision.md` first — swaggo annotations on the handler method are required before the route is considered done; spec is served via Scalar at `/api/docs`.
0. **Handler returning data or an error?** Check `references/response-error-decision.md` first — always through `shared/response`/`shared/error`, never raw `c.JSON`.
1. **Classify the task**: new feature (full vertical), addition to an existing feature, new entity/model only, or shared/cross-cutting code.
2. **New feature**: one file per layer named `{feature}.*` — `routers/{feature}.router.go`, `internal/handler/{feature}.handler.go`, `internal/usecase/{feature}.usecase.go` + `{feature}.implem.go`, `internal/repository/{feature}.repository.go` + `{feature}.implem.go`, `internal/domain/requestForm/{feature}.go`, `internal/domain/responseForm/{feature}.go`. Add `models/{entity}.go` only if a new GORM entity is introduced — feature and entity are not always 1:1 (e.g. `auth` feature may use existing `User` model, no new model needed).
3. **Addition to existing feature**: add methods to that feature's existing files in each layer — don't create a second `{feature}.*` file in the same layer.
4. **Shared/cross-feature logic**: goes in `shared/{constants,enums,error,logger,middlewares,response,utils}`, `third-party/` (external API integrations, paired interface+implem), or `infrastructure/` (config, database) — never duplicated per-feature.
5. **Wire it up**: add every new constructor as an `fx.Provide(...)` entry in `cmd/app/serve.go` per `references/dependency-injection-decision.md`.
6. **Before finalizing any plan**: confirm `internal/domain` (requestForm/responseForm) is only imported by `routers/` and `internal/handler/` — `usecase` and `repository` never import it, they operate on `models/` or plain params.

## Rules & Constraints

- Layer direction is one-way: `router → handler → usecase (interface) → usecase (impl) → repository (interface) → repository (impl) → models`. Handler never calls repository directly, skipping usecase. Usecase never imports `gin`/HTTP types.
- `requestForm`/`responseForm` are transport DTOs owned by the handler layer; `usecase`/`repository` never import `internal/domain` — this keeps business logic transport-agnostic.
- `usecase` and `repository` each split into paired files: `{feature}.usecase.go`/`{feature}.repository.go` define the interface only; `{feature}.implem.go` holds the concrete struct + constructor. Don't merge interface and impl into one file.
- `third-party/` integrations follow the same interface+implem pairing as repositories (e.g. `mailer.interface.go` + `mailer.implem.go`) so they can be mocked at the usecase boundary the same way repositories are.
- `models/composeModel/` holds cross-entity query result structs (joins, aggregates) — not a place for request/response DTOs; those stay in `internal/domain`.
- `models/view/` mirrors read-only DB views — flag to the user if the underlying view doesn't exist yet in `migrations/` before adding a model for it.
- All fx wiring is centralized in `cmd/app/serve.go`, the entrypoint — single source of truth for what's running.
- Feature and entity names are illustrative unless the project already has them — confirm actual feature/entity names before scaffolding, same caveat as `frontend-module`.

## Output Format

A file-placement plan: one target path per new/changed file, each tagged by layer and justified by the rule that placed it there.

## Example

**Input:**
```
Add a "password reset" flow to the auth feature — needs a new usecase method
and a shared mailer also used by the notifications feature.
```

**Output:**
```
internal/handler/auth.handler.go              — add method (existing feature file)
internal/usecase/auth.usecase.go               — add interface method
internal/usecase/auth.implem.go                 — add impl
internal/domain/requestForm/auth.go             — add ResetPasswordRequest
internal/domain/responseForm/auth.go            — add ResetPasswordResponse
third-party/mailer/mailer.interface.go          — shared (reused by auth + notifications, not duplicated per feature)
third-party/mailer/mailer.implem.go             — shared implem
cmd/app/serve.go                                — add fx.Provide for mailer.NewMailer (if not already wired)
```
