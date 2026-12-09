package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	IDUser    string `json:"id_user"`
	Role      string `json:"role"`
	UpdatedAt int64  `json:"updated_at"`
	Type      string `json:"type"`
	jwt.RegisteredClaims
}

func GenerateAccessToken(userId, role string, updatedAt time.Time, secret string) (string, error) {
	now := time.Now().UTC()
	claims := &Claims{
		IDUser:    userId,
		Role:      role,
		UpdatedAt: updatedAt.UTC().UnixMicro(),
		Type:      "access_token",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func GenerateRefreshToken(userId, role string, updatedAt time.Time, secret string, rememberMe bool) (string, error) {
	now := time.Now().UTC()
	duration := 24 * time.Hour
	if rememberMe {
		duration = 7 * 24 * time.Hour
	}

	claims := &Claims{
		IDUser:    userId,
		Role:      role,
		UpdatedAt: updatedAt.UTC().UnixMicro(),
		Type:      "refresh_token",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateAuthToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("token tidak valid")
}
