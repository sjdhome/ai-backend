# Configuration

This document describes the configuration system for the AI Backend application.

## Overview

The application uses [Viper](https://github.com/spf13/viper) for configuration management, supporting:

- **Configuration files** (YAML, JSON, TOML, etc.)
- **Environment variables** with `APP_` prefix
- **Command-line flags** for specifying config file path

### Priority

Configuration values are loaded with the following priority (highest to lowest):

1. Environment variables
2. Configuration file
3. Default values

## Configuration File

By default, the application looks for a config file named `config.yaml` (or `config.json`, `config.toml`) in:

1. Current working directory (`./`)
2. `./config/` directory
3. `/etc/ai-backend/`

You can also specify a custom config file path using the `-config` flag:

```bash
./ai-backend -config /path/to/config.yaml
```

See `config.example.yaml` for a complete example configuration file.

## Environment Variables

All configuration options can be set via environment variables using the `APP_` prefix.
Nested keys use underscore (`_`) as separator.

Examples:

| Config Key | Environment Variable |
|------------|---------------------|
| `server.address` | `APP_SERVER_ADDRESS` |
| `database.url` | `APP_DATABASE_URL` |
| `database.max_conns` | `APP_DATABASE_MAX_CONNS` |
| `auth.jwt_secret` | `APP_AUTH_JWT_SECRET` |
| `chat.default_model` | `APP_CHAT_DEFAULT_MODEL` |

## Configuration Options

### Server

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `server.address` | string | `:8080` | HTTP server listen address |

### Database

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `database.url` | string | **required** | PostgreSQL connection URL |
| `database.max_conns` | int | `25` | Maximum number of connections in pool |
| `database.min_conns` | int | `5` | Minimum number of connections in pool |
| `database.max_conn_lifetime` | duration | `1h` | Maximum connection lifetime |
| `database.max_conn_idle_time` | duration | `30m` | Maximum connection idle time |

### Auth

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `auth.jwt_secret` | string | **required** | JWT signing secret (min 32 chars) |
| `auth.access_token_expiry` | duration | `15m` | Access token expiration time |
| `auth.refresh_token_expiry` | duration | `720h` | Refresh token expiration time (30 days) |
| `auth.argon2_memory` | int | `65536` | Argon2 memory parameter (64 MB) |
| `auth.argon2_iterations` | int | `3` | Argon2 iterations parameter |
| `auth.argon2_parallelism` | int | `4` | Argon2 parallelism parameter |
| `auth.argon2_salt_length` | int | `16` | Argon2 salt length |
| `auth.argon2_key_length` | int | `32` | Argon2 key length |

### Chat

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `chat.default_model` | string | `gpt-4o` | Default AI model for new conversations |
| `chat.max_message_length` | int | `100000` | Maximum message content length |
| `chat.max_title_length` | int | `200` | Maximum conversation title length |
| `chat.default_page_size` | int | `20` | Default pagination page size |
| `chat.max_page_size` | int | `100` | Maximum pagination page size |
| `chat.ws_ping_interval` | duration | `30s` | WebSocket ping interval |
| `chat.ws_pong_timeout` | duration | `60s` | WebSocket pong timeout |
| `chat.ws_write_timeout` | duration | `10s` | WebSocket write timeout |
| `chat.ws_max_message_size` | int | `524288` | WebSocket max message size (512KB) |
| `chat.ws_read_buffer_size` | int | `1024` | WebSocket read buffer size |
| `chat.ws_write_buffer_size` | int | `1024` | WebSocket write buffer size |

## Validation

The application validates configuration on startup:

- `database.url` is required
- `auth.jwt_secret` is required and must be at least 32 characters
- `database.min_conns` cannot exceed `database.max_conns`
- `auth.refresh_token_expiry` must be greater than `auth.access_token_expiry`
- `chat.max_page_size` must be at least `chat.default_page_size`
- Various positive value constraints

## Quick Start

### Minimal Configuration (Environment Variables)

```bash
export APP_DATABASE_URL='postgres://user:password@localhost:5432/ai_backend?sslmode=disable'
export APP_AUTH_JWT_SECRET='your-secret-key-at-least-32-characters-long'
./ai-backend
```

### Using Configuration File

1. Copy the example config:
   ```bash
   cp config.example.yaml config.yaml
   ```

2. Edit `config.yaml` with your settings

3. Run the application:
   ```bash
   ./ai-backend
   ```

### Development

For development, you can create a `config.yaml` in the project root:

```yaml
server:
  address: ":8080"

database:
  url: "postgres://localhost:5432/ai_backend_dev?sslmode=disable"

auth:
  jwt_secret: "development-secret-key-at-least-32-chars"
  access_token_expiry: 1h  # longer for development
```

Then run with `make dev`.
