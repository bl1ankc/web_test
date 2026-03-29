package middleware

import (
	"net/http"
	"net/url"

	"github.com/example/webapp/internal/auth"
	"github.com/gin-gonic/gin"
)

// RequireAuthHTML redirects unauthenticated browser requests to /login?next=...
// using HttpOnly cookie (same JWT as API). Use for protected HTML routes only.
func RequireAuthHTML(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(auth.CookieName)
		if err != nil || token == "" {
			next := c.Request.URL.RequestURI()
			c.Redirect(http.StatusFound, "/login?next="+url.QueryEscape(next))
			c.Abort()
			return
		}
		claims, err := auth.ParseJWT(secret, token)
		if err != nil {
			auth.ClearAuthCookie(c.Writer)
			c.Redirect(http.StatusFound, "/login?next="+url.QueryEscape(c.Request.URL.RequestURI()))
			c.Abort()
			return
		}
		c.Set(AuthUserIDKey, claims.UserID)
		c.Set(AuthUsernameKey, claims.Username)
		c.Next()
	}
}
