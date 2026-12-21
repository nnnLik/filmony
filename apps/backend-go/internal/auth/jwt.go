package auth

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// DecodeSessionJWT validates a session token and returns the user id (sub claim).
func DecodeSessionJWT(secret, token string) (uuid.UUID, error) {
	if secret == "" {
		return uuid.UUID{}, fmt.Errorf("jwt secret not configured")
	}
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("invalid session token: %w", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return uuid.UUID{}, fmt.Errorf("invalid claims")
	}
	if typ, _ := claims["typ"].(string); typ != "session" {
		return uuid.UUID{}, fmt.Errorf("unexpected token type")
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return uuid.UUID{}, fmt.Errorf("missing subject")
	}
	id, err := uuid.Parse(sub)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("invalid subject: %w", err)
	}
	return id, nil
}
