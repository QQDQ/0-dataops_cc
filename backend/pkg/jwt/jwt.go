package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
)

var (
	// ErrInvalidToken 无效的 token
	ErrInvalidToken = errors.New("invalid token")
	// ErrExpiredToken 过期的 token
	ErrExpiredToken = errors.New("expired token")
)

// Claims JWT 声明
type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.StandardClaims
}

// Config JWT 配置
type Config struct {
	Secret     string        // 密钥
	Expiration time.Duration // 过期时间
}

var defaultConfig *Config

// Initialize 初始化 JWT
func Initialize(cfg Config) {
	defaultConfig = &cfg
}

// GenerateToken 生成 token
func GenerateToken(userID, username, role string) (string, error) {
	if defaultConfig == nil {
		return "", errors.New("jwt not initialized")
	}

	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		StandardClaims: jwt.StandardClaims{
			Id:        uuid.New().String(),
			IssuedAt:  now.Unix(),
			ExpiresAt: now.Add(defaultConfig.Expiration).Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(defaultConfig.Secret))
}

// ParseToken 解析 token
func ParseToken(tokenString string) (*Claims, error) {
	if defaultConfig == nil {
		return nil, errors.New("jwt not initialized")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(defaultConfig.Secret), nil
	})

	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok {
			if ve.Errors&jwt.ValidationErrorExpired != 0 {
				return nil, ErrExpiredToken
			}
		}
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

