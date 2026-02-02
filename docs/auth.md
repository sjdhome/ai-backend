# Authentication System

This project implements a token-based authentication system using Access Token (JWT) and Refresh Token (opaque).

## Architecture

```
Access Token (JWT, 15min) + Refresh Token (Opaque, 30 days)
├── Access Token: stateless validation, no DB lookup
└── Refresh Token: stored in DB, supports revocation and rotation
```

## Directory Structure

```
ai-backend/
├── auth/
│   ├── auth.go          # Module entry, New(), RegisterRoutes()
│   ├── handler.go       # HTTP handlers
│   ├── middleware.go    # JWT validation middleware
│   ├── service.go       # Password hashing (Argon2id)
│   ├── token.go         # JWT and refresh token utilities
│   ├── config.go        # Configuration struct
│   └── errors.go        # Custom error types
└── ...
```

## Configuration

The auth module requires the following environment variable:

```bash
export JWT_SECRET='your-secret-key-at-least-32-characters'
```

Default configuration values:
- Access Token Expiry: 15 minutes
- Refresh Token Expiry: 30 days
- Argon2id: memory=64MB, iterations=3, parallelism=4, salt=16B, key=32B

## API Endpoints

### Public Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/auth/register` | Register a new user |
| POST | `/auth/login` | Login and get tokens |
| POST | `/auth/refresh` | Refresh access token |
| POST | `/auth/logout` | Revoke current session |

### Protected Endpoints (require Access Token)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/auth/logout-all` | Revoke all sessions |
| GET | `/auth/me` | Get current user info |
| GET | `/auth/sessions` | List active sessions |
| DELETE | `/auth/sessions/:id` | Revoke specific session |

## Request/Response Examples

### Register

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username": "testuser", "password": "password123"}'
```

Response:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "username": "testuser",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "testuser", "password": "password123", "device_name": "Chrome on Mac"}'
```

Response:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "base64-encoded-random-token",
  "expires_at": "2024-01-01T00:15:00Z",
  "token_type": "Bearer"
}
```

### Refresh Token

```bash
curl -X POST http://localhost:8080/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "your-refresh-token"}'
```

Response: Same as login response with new tokens.

### Get Current User

```bash
curl http://localhost:8080/auth/me \
  -H "Authorization: Bearer your-access-token"
```

### List Sessions

```bash
curl http://localhost:8080/auth/sessions \
  -H "Authorization: Bearer your-access-token"
```

### Logout

```bash
curl -X POST http://localhost:8080/auth/logout \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "your-refresh-token"}'
```

### Logout All Sessions

```bash
curl -X POST http://localhost:8080/auth/logout-all \
  -H "Authorization: Bearer your-access-token"
```

## Using Auth Middleware

To protect routes with authentication:

```go
import "github.com/sjdhome/ai-backend/auth"

// In your route setup
protected := e.Group("/api")
protected.Use(authModule.RequireAuth())

// In your handler
func handleProtected(c echo.Context) error {
    userID, ok := auth.GetUserID(c)
    if !ok {
        return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
    }

    username, _ := auth.GetUsername(c)

    // Use userID and username...
}
```

## Security Features

- **Argon2id Password Hashing**: Industry-standard password hashing with configurable parameters
- **Token Rotation**: Refresh tokens are rotated on each use
- **Session Management**: Users can view and revoke individual sessions
- **Constant-Time Comparison**: Password verification uses constant-time comparison to prevent timing attacks

## Database Tables

### users

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| username | VARCHAR(50) | Unique username |
| password_hash | TEXT | Argon2id hash |
| created_at | TIMESTAMPTZ | Creation time |
| updated_at | TIMESTAMPTZ | Last update time |
| deleted_at | TIMESTAMPTZ | Soft delete time |

### refresh_tokens

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| user_id | UUID | Foreign key to users |
| token_hash | TEXT | SHA-256 hash of token |
| device_name | VARCHAR(255) | Optional device name |
| expires_at | TIMESTAMPTZ | Expiration time |
| created_at | TIMESTAMPTZ | Creation time |
| last_used_at | TIMESTAMPTZ | Last usage time |
| revoked_at | TIMESTAMPTZ | Revocation time |
