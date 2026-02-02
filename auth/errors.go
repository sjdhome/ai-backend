package auth

import "errors"

var (
	// ErrInvalidCredentials indicates invalid username or password
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrUsernameExists indicates the username is already taken
	ErrUsernameExists = errors.New("username already exists")

	// ErrUserNotFound indicates the user was not found
	ErrUserNotFound = errors.New("user not found")

	// ErrInvalidToken indicates the token is invalid or expired
	ErrInvalidToken = errors.New("invalid or expired token")

	// ErrTokenRevoked indicates the token has been revoked
	ErrTokenRevoked = errors.New("token has been revoked")

	// ErrSessionNotFound indicates the session was not found
	ErrSessionNotFound = errors.New("session not found")

	// ErrUnauthorized indicates the request is not authorized
	ErrUnauthorized = errors.New("unauthorized")

	// ErrInvalidRequest indicates the request body is invalid
	ErrInvalidRequest = errors.New("invalid request")
)
