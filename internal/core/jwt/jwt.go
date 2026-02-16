package jwt

import (
	"time"

	"tenderin-api/internal/core/config"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type JWT struct {
	issuer     string
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func New(cfg *config.Config) *JWT {
	return &JWT{
		issuer:     cfg.JWTIssuer,
		secret:     []byte(cfg.JWTSecret),
		accessTTL:  time.Duration(cfg.AccessTTLMin) * time.Minute,
		refreshTTL: time.Duration(cfg.RefreshTTLDays) * 24 * time.Hour,
	}
}

type Claims struct {
	UserID   uint64 `json:"uid"`
	PlanCode string `json:"plan"`
	jwtlib.RegisteredClaims
}

func (j *JWT) SignAccess(userID uint64, planCode string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(j.accessTTL)

	claims := Claims{
		UserID:   userID,
		PlanCode: planCode,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   "access",
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(exp),
		},
	}

	t := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	s, err := t.SignedString(j.secret)
	return s, exp, err
}

func (j *JWT) ParseAccess(token string) (*Claims, error) {
	parsed, err := jwtlib.ParseWithClaims(token, &Claims{}, func(t *jwtlib.Token) (interface{}, error) {
		return j.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, jwtlib.ErrTokenInvalidClaims
	}
	return claims, nil
}

func (j *JWT) RefreshTTL() time.Duration { return j.refreshTTL }
