package auth

import (
	"time"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

const AccessClaimsKey = "accessClaims"

type AccessClaims struct {
	UserID uint   `json:"uid"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserID       uint `json:"uid"`
	TokenVersion uint `json:"tv"`
	jwt.RegisteredClaims
}

type JWTSigner struct {
	secret []byte
}

func NewJWTSigner(secret string) *JWTSigner {
	return &JWTSigner{secret: []byte(secret)}
}

func (s *JWTSigner) SignAcess(user *domain.User) (string, error) {
	now := time.Now()
	claims := &AccessClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "go-rbac-playground",
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.secret)
}

func (s *JWTSigner) SignRefresh(user *domain.User) (string, error) {

	now := time.Now()
	claims := RefreshClaims{
		UserID:       user.ID,
		TokenVersion: user.RefreshTokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			Issuer:    "go-rbac-playground",
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.secret)
}

func (s *JWTSigner) ParseRefresh(token string) (*RefreshClaims, error) {
	t, err := jwt.ParseWithClaims(token, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		return s.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if !t.Valid {
		return nil, jwt.ErrInvalidKey
	}

	claims, ok := t.Claims.(*RefreshClaims)
	if !ok {
		return nil, jwt.ErrInvalidKey
	}

	return claims, nil
}
