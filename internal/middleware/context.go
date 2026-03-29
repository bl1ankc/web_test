package middleware

import "github.com/gin-gonic/gin"

// AuthUserIDUint returns the authenticated user id set by JWTAuth / RequireAuthHTML.
func AuthUserIDUint(c *gin.Context) (uint, bool) {
	v, ok := c.Get(AuthUserIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(uint)
	return id, ok
}
