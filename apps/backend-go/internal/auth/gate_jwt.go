package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// IssueGateSessionJWT creates a gate session token matching Python gate auth.
func IssueGateSessionJWT(secret string, gateRequestID uuid.UUID, maxAgeSeconds int64) (string, error) {
	if maxAgeSeconds <= 0 {
		maxAgeSeconds = 60 * 60 * 24 * 30
	}
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": gateRequestID.String(),
		"typ": "gate_session",
		"iat": now,
		"exp": now + maxAgeSeconds,
	})
	return token.SignedString([]byte(secret))
}

// DecodeGateSessionJWT validates a gate session JWT and returns the gate access request id.
func DecodeGateSessionJWT(secret, token string) (uuid.UUID, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		return uuid.Nil, errors.New("invalid gate session")
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, errors.New("invalid gate session")
	}
	if typ, _ := claims["typ"].(string); typ != "gate_session" {
		return uuid.Nil, errors.New("invalid gate session")
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return uuid.Nil, errors.New("invalid gate session")
	}
	id, err := uuid.Parse(sub)
	if err != nil {
		return uuid.Nil, errors.New("invalid gate session")
	}
	return id, nil
}
