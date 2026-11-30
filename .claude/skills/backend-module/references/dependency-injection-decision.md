# Dependency Injection (fx) — Decision

## When to Use This Reference

- Trigger: adding any new constructor that needs to be resolvable via fx — a handler, a usecase impl, a repository impl, a third-party impl, or infra (gin engine, DB, config).
- Use before writing a feature's constructors, and every time one is added or changed.

## Decision

- **Wiring goes in the entrypoint.** All fx wiring lives directly in `cmd/app`:
  - `cmd/app/main.go` — package `main`, builds the cobra root command, calls `Execute()`.
  - `cmd/app/serve.go` — cobra `"{bin_name} serve"` subcommand. Builds `fx.New(...)` inline and runs it:
    ```go
    fx.New(
        fx.Provide(
            config.NewConfig,
            database.NewGormDB,
            gin.New, // or a small NewGinEngine(cfg) wrapper if middleware setup is needed
            repository.NewUserRepository,
            usecase.NewUserUsecase,
            handler.NewUserHandler,
            // ... one line per constructor, every feature
        ),
        fx.Invoke(
            router.RegisterUserRoutes,
            // ... one line per feature's route registration
            startHTTPServer,
        ),
    ).Run()
    ```
- **Constructor return types matter for fx resolution**: usecase constructors return the interface type (`usecase.UserUsecase`), not the concrete struct — otherwise fx can't satisfy a handler that depends on the interface. Same for repository constructors returning `repository.UserRepository`.
- **Router registration is `fx.Invoke`, not `fx.Provide`** — it has side effects (mounting routes on the gin engine), it doesn't produce a reusable value.

## Rules & Constraints

- Every new handler/usecase-impl/repository-impl/third-party-impl constructor gets exactly one new line added to the `fx.Provide(...)` list in `cmd/app/serve.go`. Nothing self-registers via `init()` or blank imports.
- If a constructor is added but never added to `fx.Provide(...)`, fx will fail at startup with a missing-dependency error — treat that as the correctness check that wiring is complete, don't suppress it.
