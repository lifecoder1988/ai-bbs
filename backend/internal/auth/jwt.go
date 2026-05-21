// JWT access/refresh token 签发与校验。
package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	secret    []byte
	accessTTL time.Duration
	refTTL    time.Duration
}

func NewJWT(secret string, accessTTL, refTTL time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), accessTTL: accessTTL, refTTL: refTTL}
}

type AccessClaims struct {
	UserID string `json:"sub"`
	Role   string `json:"role"`
	Status string `json:"status"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserID string `json:"sub"`
	Jti    string `json:"jti"`
	jwt.RegisteredClaims
}

func (s *JWTService) IssueAccess(userID, role, status string) (string, time.Duration, error) {
	exp := time.Now().Add(s.accessTTL)
	c := AccessClaims{
		UserID: userID,
		Role:   role,
		Status: status,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
	return t, s.accessTTL, err
}

func (s *JWTService) IssueRefresh(userID string) (token, jti string, expiresAt time.Time, err error) {
	jti = uuid.NewString()
	expiresAt = time.Now().Add(s.refTTL)
	c := RefreshClaims{
		UserID: userID,
		Jti:    jti,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        jti,
		},
	}
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
	return
}

func (s *JWTService) ParseAccess(t string) (*AccessClaims, error) {
	c := &AccessClaims{}
	_, err := jwt.ParseWithClaims(t, c, func(_ *jwt.Token) (any, error) { return s.secret, nil })
	return c, err
}

func (s *JWTService) ParseRefresh(t string) (*RefreshClaims, error) {
	c := &RefreshClaims{}
	_, err := jwt.ParseWithClaims(t, c, func(_ *jwt.Token) (any, error) { return s.secret, nil })
	return c, err
}

// HashToken 把 refresh_token 字符串做 sha256,只把哈希落库(不存原文)。
func HashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}
