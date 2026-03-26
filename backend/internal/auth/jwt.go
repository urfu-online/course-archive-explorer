package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is returned after parsing a token (MapClaims-based).
type Claims struct {
	UserID uint
	Email  string
}

func SignToken(secret string, userID uint, email string, ttl time.Duration) (string, error) {
	if secret == "" {
		return "", errors.New("empty jwt secret")
	}
	// MapClaims avoids struct-embedding quirks with jwt/v5 + RegisteredClaims.
	claims := jwt.MapClaims{
		"uid":   float64(userID),
		"email": email,
		"exp":   time.Now().Add(ttl).Unix(),
		"iat":   time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ParseToken(secret, tokenString string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	mc, ok := t.Claims.(jwt.MapClaims)
	if !ok || !t.Valid {
		return nil, errors.New("invalid token")
	}
	var uid uint
	switch v := mc["uid"].(type) {
	case float64:
		uid = uint(v)
	case int64:
		uid = uint(v)
	default:
		return nil, errors.New("invalid uid claim")
	}
	email, _ := mc["email"].(string)
	return &Claims{UserID: uid, Email: email}, nil
}
