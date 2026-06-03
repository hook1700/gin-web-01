package middleware

import (
	"errors"
	"strings"
	"time"

	"gin-web-01/pkg/response"
	"gin-web-01/pkg/util"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

const (
	CtxUserID   = "user_id"
	CtxUsername = "username"

	// 请求头：客户端携带 refresh token 用于自动续期
	HeaderRefreshToken = "X-Refresh-Token"
	// 响应头：中间件返回新签发的 token，客户端需替换本地缓存
	HeaderNewAccessToken  = "X-New-Access-Token"
	HeaderNewRefreshToken = "X-New-Refresh-Token"
)

// JWTAuth JWT 认证中间件，支持 refresh token 自动续期。
//
// 客户端使用方式：
//  1. 正常请求时在 Authorization 头携带  "Bearer <access_token>"。
//  2. 当 access token 临近过期或刚过期时，可在 X-Refresh-Token 头同时带上 refresh token；
//     中间件会校验 refresh token 并签发新的 access token，通过响应头 X-New-Access-Token 返回。
//  3. 客户端读取响应头并更新本地 token，然后继续后续请求即可。
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Unauthorized(c, "invalid authorization format, expect 'Bearer <token>'")
			c.Abort()
			return
		}

		accessToken := parts[1]
		claims, err := util.ParseAccessToken(accessToken)
		if err != nil {
			// 仅当 access token 过期时，才尝试用 refresh token 续期
			if !isTokenExpired(err) {
				response.Unauthorized(c, "invalid token: "+err.Error())
				c.Abort()
				return
			}

			newClaims, ok := tryRefresh(c)
			if !ok {
				// tryRefresh 内部已经写入错误响应
				return
			}
			claims = newClaims
		} else {
			// access token 仍然有效，但若临近过期且客户端带了 refresh token，提前续期
			if shouldProactiveRefresh(claims) {
				_, _ = tryProactiveRefresh(c)
			}
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUsername, claims.Username)
		c.Next()
	}
}

// GetUserID 从上下文获取当前登录用户 ID
func GetUserID(c *gin.Context) (uint64, bool) {
	v, ok := c.Get(CtxUserID)
	if !ok {
		return 0, false
	}
	id, ok := v.(uint64)
	return id, ok
}

// ----- 内部辅助 -----

// isTokenExpired 判断 jwt 解析错误是否为过期错误
func isTokenExpired(err error) bool {
	if err == nil {
		return false
	}
	var ve *jwt.ValidationError
	if errors.As(err, &ve) {
		return ve.Errors&jwt.ValidationErrorExpired != 0
	}
	return strings.Contains(strings.ToLower(err.Error()), "expired")
}

// tryRefresh 当 access token 过期时，使用 refresh token 续期。
// 成功时把新的 access/refresh token 写入响应头并返回新的 claims；
// 失败时已经写入 401 响应并 Abort，调用方直接返回即可。
func tryRefresh(c *gin.Context) (*util.Claims, bool) {
	refreshToken := c.GetHeader(HeaderRefreshToken)
	if refreshToken == "" {
		response.Unauthorized(c, "access token expired, please login again")
		c.Abort()
		return nil, false
	}

	rClaims, err := util.ParseRefreshToken(refreshToken)
	if err != nil {
		response.Unauthorized(c, "invalid refresh token: "+err.Error())
		c.Abort()
		return nil, false
	}

	pair, err := util.GenerateTokenPair(rClaims.UserID, rClaims.Username)
	if err != nil {
		response.Unauthorized(c, "issue new token failed: "+err.Error())
		c.Abort()
		return nil, false
	}

	c.Header(HeaderNewAccessToken, pair.AccessToken)
	c.Header(HeaderNewRefreshToken, pair.RefreshToken)

	return &util.Claims{
		UserID:    rClaims.UserID,
		Username:  rClaims.Username,
		TokenType: util.TokenTypeAccess,
	}, true
}

// shouldProactiveRefresh 判断是否需要在 access token 过期前主动续期
func shouldProactiveRefresh(claims *util.Claims) bool {
	threshold := util.RefreshThreshold()
	if threshold <= 0 || claims == nil || claims.ExpiresAt == nil {
		return false
	}
	return time.Until(claims.ExpiresAt.Time) <= threshold
}

// tryProactiveRefresh access token 仍有效但临近过期，使用 refresh token 提前续期。
// 不影响主流程，失败时静默忽略。
func tryProactiveRefresh(c *gin.Context) (*util.TokenPair, bool) {
	refreshToken := c.GetHeader(HeaderRefreshToken)
	if refreshToken == "" {
		return nil, false
	}
	rClaims, err := util.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, false
	}
	pair, err := util.GenerateTokenPair(rClaims.UserID, rClaims.Username)
	if err != nil {
		return nil, false
	}
	c.Header(HeaderNewAccessToken, pair.AccessToken)
	c.Header(HeaderNewRefreshToken, pair.RefreshToken)
	return pair, true
}
