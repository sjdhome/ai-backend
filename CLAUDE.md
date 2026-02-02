# CLAUDE.md

## Build

- Use `make build` instead of `go build`.

## Testing

- Each module must have corresponding tests.
- Test files should be named `*_test.go` and placed in the same package.
- Use `make test` to run all tests.
- Focus on testing service/business logic, not HTTP handlers.
- Use table-driven tests with `t.Run()` for multiple test cases.
- **Do not write trivial tests** that only construct a struct and verify field values are equal. Such tests are useless since Go's struct assignment is guaranteed to work correctly.

## Documentation

- Design documents should be placed in the `docs/` directory.
- When adding or modifying features, update the relevant documentation in `docs/`.
- Use Markdown format for all documentation files.
- All documentation in `docs/` must be written in English only.

## Database

- Use `make sqlc` to regenerate code after modifying SQL queries.
- Do not manually edit files in `db/sqlc/` directory.
- Create new migration files instead of modifying existing ones.
- See `docs/database.md` for detailed database development guide.
- **All Conversation and Message UUIDs must use UUIDv7** (`uuid.Must(uuid.NewV7())`) for database storage efficiency.
