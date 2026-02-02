# Database Integration

This project uses PostgreSQL as the database, with the following tools:

- **golang-migrate**: Database migration management
- **sqlc**: Generate type-safe Go code from SQL
- **pgx/v5**: PostgreSQL driver

## Directory Structure

```
ai-backend/
├── db/
│   ├── migrations/              # Migration files
│   │   ├── 000001_create_conversations_table.up.sql
│   │   ├── 000001_create_conversations_table.down.sql
│   │   ├── 000002_create_messages_table.up.sql
│   │   ├── 000002_create_messages_table.down.sql
│   │   ├── 000003_create_users_table.up.sql
│   │   ├── 000003_create_users_table.down.sql
│   │   ├── 000004_create_refresh_tokens_table.up.sql
│   │   ├── 000004_create_refresh_tokens_table.down.sql
│   │   ├── 000005_add_user_id_to_conversations.up.sql
│   │   └── 000005_add_user_id_to_conversations.down.sql
│   ├── queries/                 # SQL query files
│   │   ├── conversations.sql
│   │   ├── messages.sql
│   │   ├── users.sql
│   │   └── refresh_tokens.sql
│   ├── sqlc/                    # Generated code (do not edit manually)
│   └── db.go                    # Database connection management
├── sqlc.yaml                    # sqlc configuration
└── ...
```

## Quick Start

### 1. Install Development Tools

```bash
make tools
```

This installs:
- `sqlc` - SQL code generator
- `migrate` - Database migration tool

### 2. Configure Database

Create a PostgreSQL database and set the environment variable:

```bash
createdb ai_backend
export DATABASE_URL='postgres://localhost:5432/ai_backend?sslmode=disable'
```

### 3. Generate Code

```bash
make sqlc
```

### 4. Start Application

```bash
make build
./bin/ai-backend
```

The application automatically runs database migrations on startup.

## Makefile Commands

| Command | Description |
|---------|-------------|
| `make sqlc` | Generate Go code from SQL queries |
| `make migrate-up` | Run all pending migrations (backup, app auto-migrates normally) |
| `make migrate-down` | Rollback the most recent migration |
| `make migrate-create` | Create new migration files |
| `make tools` | Install development tools |
| `make db-setup` | One-click setup (generate code) |

## Development Workflow

### Adding a New Table

1. Create migration files:
   ```bash
   make migrate-create
   # Enter migration name, e.g.: create_users_table
   ```

2. Edit the generated `.up.sql` and `.down.sql` files

3. Add query file in `db/queries/` directory

4. Regenerate code:
   ```bash
   make sqlc
   ```

5. Rebuild and start the application; migrations run automatically

### Modifying Existing Tables

1. Create a new migration file (do not modify existing migrations)
2. Update related query files
3. Regenerate code

### Adding New Queries

1. Add queries to the appropriate file in `db/queries/`
2. Use sqlc comments to specify query name and return type:
   ```sql
   -- name: GetUserByID :one
   SELECT * FROM users WHERE id = $1;

   -- name: ListUsers :many
   SELECT * FROM users ORDER BY created_at DESC;

   -- name: CreateUser :exec
   INSERT INTO users (id, name) VALUES ($1, $2);
   ```

3. Regenerate code: `make sqlc`

## sqlc Query Types

| Type | Description |
|------|-------------|
| `:one` | Returns single row, error if no result |
| `:many` | Returns slice of rows |
| `:exec` | Returns nothing |
| `:execrows` | Returns affected row count |
| `:execresult` | Returns sql.Result |

## Type Mappings

The following type mappings are configured in sqlc.yaml:

| Database Type | Go Type |
|---------------|---------|
| `uuid` | `github.com/google/uuid.UUID` |
| `uuid` (nullable) | `github.com/google/uuid.NullUUID` |
| `conversations.metadata` | `model.ConversationMetadata` |
| `messages.metadata` | `model.MessageMetadata` |

## Transaction Support

Use the `db.WithTx()` method to execute transactions:

```go
err := database.WithTx(ctx, func(q *sqlc.Queries) error {
    // Execute multiple operations within a transaction
    conv, err := q.CreateConversation(ctx, params)
    if err != nil {
        return err
    }

    _, err = q.CreateMessage(ctx, messageParams)
    return err
})
```

## Migration Mechanism

- Migration files are embedded into the binary using `embed.FS`
- Migrations run automatically on application startup
- Migration version info is stored in the `schema_migrations` table
- Makefile migration commands are provided as debugging fallback only

## Important Notes

1. **Do not manually edit files in `db/sqlc/` directory** - they will be overwritten by `make sqlc`
2. **Do not modify already-applied migration files** - create new migrations to alter table structures
3. **Migrations should be idempotent** - ensure `.down.sql` correctly rolls back `.up.sql` changes
4. **Metadata types must implement `Scan` and `Value` interfaces** - see `model/model.go`
