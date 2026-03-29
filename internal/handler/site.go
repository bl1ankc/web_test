package handler

import (
	"github.com/example/webapp/internal/config"
	"github.com/example/webapp/internal/repository"
	"github.com/gin-gonic/gin"
)

// SiteInfo exposes public site copy, contact, and post count.
func SiteInfo(cfg *config.Config, posts *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var n int64
		if posts != nil {
			n, _ = posts.CountPublished()
		}
		c.JSON(200, gin.H{
			"site_name":     cfg.SiteName,
			"contact_email": cfg.ContactEmail,
			"site_intro":    cfg.SiteIntro,
			"post_count":    n,
		})
	}
}
