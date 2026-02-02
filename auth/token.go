package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims represents the JWT claims
type Claims struct {
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
	jwt.RegisteredClaims
}

// TokenPair represents an access token and refresh token pair
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// GenerateAccessToken generates a new JWT access token
func (m *Module) GenerateAccessToken(userID uuid.UUID, username string) (string, time.Time, error) {
	expiresAt := time.Now().Add(m.config.AccessTokenExpiry)

	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "ai-backend",
			Subject:   userID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(m.config.JWTSecret))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, expiresAt, nil
}

// ValidateAccessToken validates a JWT access token and returns the claims
func (m *Module) ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.config.JWTSecret), nil
	})

	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// GenerateRefreshToken generates a new opaque refresh token
// Returns the raw token (to send to client) and the hash (to store in DB)
func (m *Module) GenerateRefreshToken() (string, string, error) {
	// Generate 32 random bytes
	tokenBytes, err := GenerateRandomBytes(32)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Encode as base64 for the client
	rawToken := base64.URLEncoding.EncodeToString(tokenBytes)

	// Hash with SHA-256 for storage
	hash := sha256.Sum256(tokenBytes)
	tokenHash := hex.EncodeToString(hash[:])

	return rawToken, tokenHash, nil
}

// HashRefreshToken hashes a raw refresh token for database lookup
func HashRefreshToken(rawToken string) (string, error) {
	tokenBytes, err := base64.URLEncoding.DecodeString(rawToken)
	if err != nil {
		return "", fmt.Errorf("failed to decode refresh token: %w", err)
	}

	hash := sha256.Sum256(tokenBytes)
	return hex.EncodeToString(hash[:]), nil
}
