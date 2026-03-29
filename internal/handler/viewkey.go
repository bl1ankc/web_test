package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const viewerCookieName = "viewer_id"

// viewerKey returns a stable per-browser key for anonymous view deduplication (prefix a:).
// Logged-in users use u:<id>.
func viewerKey(c *gin.Context, uid *uint) string {
	if uid != nil {
		return fmt.Sprintf("u:%d", *uid)
	}
	ck, err := c.Cookie(viewerCookieName)
	if err != nil || ck == "" {
		ck = uuid.New().String()
		c.SetCookie(viewerCookieName, ck, 86400*365, "/", "", false, true)
	}
	return "a:" + ck
}
