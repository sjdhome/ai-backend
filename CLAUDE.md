# CLAUDE.md

## Build

- Use `make build` instead of `go build`.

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
