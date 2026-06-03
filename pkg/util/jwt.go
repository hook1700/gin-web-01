package util

import (
	"errors"
	"time"

	"gin-web-01/pkg/config"

	"github.com/golang-jwt/jwt/v4"
)

// Token 类型
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// 常见 token 错误
var (
	ErrConfigNotInit    = errors.New("config not initialized")
	ErrInvalidToken     = errors.New("invalid token")
	ErrTokenTypeInvalid = errors.New("invalid token type")
)

// Claims JWT 自定义载荷
type Claims struct {
	UserID    uint64 `json:"user_id"`
	Username  string `json:"username"`
	TokenType string `json:"token_type"` // access / refresh
	jwt.RegisteredClaims
}

// TokenPair access + refresh token 一对返回
type TokenPair struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	AccessTokenExpiresAt  int64  `json:"access_token_expires_at"`  // 秒级时间戳
	RefreshTokenExpiresAt int64  `json:"refresh_token_expires_at"` // 秒级时间戳
}

// GenerateToken 兼容旧接口：生成 access token
func GenerateToken(userID uint64, username string) (string, error) {
	token, _, err := generateToken(userID, username, TokenTypeAccess, accessExpire())
	return token, err
}

// GenerateAccessToken 生成 access token，返回 token 与过期时间
func GenerateAccessToken(userID uint64, username string) (string, time.Time, error) {
	return generateToken(userID, username, TokenTypeAccess, accessExpire())
}

// GenerateRefreshToken 生成 refresh token
func GenerateRefreshToken(userID uint64, username string) (string, time.Time, error) {
	return generateToken(userID, username, TokenTypeRefresh, refreshExpire())
}

// GenerateTokenPair 同时生成 access + refresh token
func GenerateTokenPair(userID uint64, username string) (*TokenPair, error) {
	access, accessExp, err := GenerateAccessToken(userID, username)
	if err != nil {
		return nil, err
	}
	refresh, refreshExp, err := GenerateRefreshToken(userID, username)
	if err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken:           access,
		RefreshToken:          refresh,
		AccessTokenExpiresAt:  accessExp.Unix(),
		RefreshTokenExpiresAt: refreshExp.Unix(),
	}, nil
}

// ParseToken 解析 token（不校验类型，由调用方按需检查）
func ParseToken(tokenStr string) (*Claims, error) {
	if config.Global == nil {
		return nil, ErrConfigNotInit
	}
	cfg := config.Global.JWT
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(cfg.Secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// ParseAccessToken 解析并校验为 access token
func ParseAccessToken(tokenStr string) (*Claims, error) {
	c, err := ParseToken(tokenStr)
	if err != nil {
		return nil, err
	}
	// 兼容历史 token：未带 token_type 字段，视为 access
	if c.TokenType != "" && c.TokenType != TokenTypeAccess {
		return nil, ErrTokenTypeInvalid
	}
	return c, nil
}

// ParseRefreshToken 解析并校验为 refresh token
func ParseRefreshToken(tokenStr string) (*Claims, error) {
	c, err := ParseToken(tokenStr)
	if err != nil {
		return nil, err
	}
	if c.TokenType != TokenTypeRefresh {
		return nil, ErrTokenTypeInvalid
	}
	return c, nil
}

// RefreshThreshold 中间件提前续期的阈值
func RefreshThreshold() time.Duration {
	if config.Global == nil {
		return 0
	}
	mins := config.Global.JWT.RefreshThreshold
	if mins <= 0 {
		return 0
	}
	return time.Duration(mins) * time.Minute
}

// ----- 内部辅助 -----

func generateToken(userID uint64, username, tokenType string, expire time.Duration) (string, time.Time, error) {
	if config.Global == nil {
		return "", time.Time{}, ErrConfigNotInit
	}
	cfg := config.Global.JWT
	now := time.Now()
	expiresAt := now.Add(expire)

	claims := Claims{
		UserID:    userID,
		Username:  username,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    cfg.Issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(cfg.Secret))
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

func accessExpire() time.Duration {
	if config.Global == nil || config.Global.JWT.ExpireHours <= 0 {
		return 24 * time.Hour
	}
	return time.Duration(config.Global.JWT.ExpireHours) * time.Hour
}

func refreshExpire() time.Duration {
	if config.Global == nil || config.Global.JWT.RefreshExpireHours <= 0 {
		// 默认是 access 的 7 倍，至少 7 天
		base := accessExpire() * 7
		if base < 7*24*time.Hour {
			base = 7 * 24 * time.Hour
		}
		return base
	}
	return time.Duration(config.Global.JWT.RefreshExpireHours) * time.Hour
}
