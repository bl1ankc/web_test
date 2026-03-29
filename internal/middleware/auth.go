package middleware

import (
	"net/http"
	"strings"

	"github.com/example/webapp/internal/auth"
	"github.com/gin-gonic/gin"
)

const (
	AuthUserIDKey   = "user_id"
	AuthUsernameKey = "username"
)

// ExtractJWTToken reads the JWT from Authorization Bearer, ?token=, or HttpOnly cookie (same order as auth middleware).
func ExtractJWTToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	const prefix = "Bearer "
	if strings.HasPrefix(h, prefix) {
		t := strings.TrimSpace(h[len(prefix):])
		if t != "" {
			return t
		}
	}
	if t := c.Query("token"); t != "" {
		return t
	}
	if ck, err := c.Cookie(auth.CookieName); err == nil && ck != "" {
		return ck
	}
	return ""
}

// JWTAuth validates Bearer tokens and sets user context.
func JWTAuth(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ExtractJWTToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
			return
		}
		claims, err := auth.ParseJWT(secret, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌无效或已过期"})
			return
		}
		c.Set(AuthUserIDKey, claims.UserID)
		c.Set(AuthUsernameKey, claims.Username)
		c.Next()
	}
}
