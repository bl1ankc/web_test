package router

import (
	"log"
	"net/http"
	"strings"

	"github.com/example/webapp/internal/config"
	"github.com/example/webapp/internal/database"
	"github.com/example/webapp/internal/handler"
	"github.com/example/webapp/internal/middleware"
	"github.com/example/webapp/internal/repository"
	appws "github.com/example/webapp/internal/websocket"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	if err := database.ApplyAdminRoles(db, cfg.AdminEmails); err != nil {
		log.Printf("admin roles: %v", err)
	}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.MaxMultipartMemory = cfg.MaxUploadMB * 1024 * 1024
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS())

	users := repository.NewUserRepository(db)
	emailTok := repository.NewEmailChangeRepository(db)
	posts := repository.NewPostRepository(db)
	engagement := repository.NewEngagementRepository(db)
	rooms := repository.NewRoomRepository(db)
	chatMsgs := repository.NewChatMessageRepository(db)
	roomHub := appws.NewRoomHub()
	secret := []byte(cfg.JWTSecret)

	authH := &handler.AuthHandler{Users: users, JWTSecret: secret}
	profileH := &handler.ProfileHandler{
		Users:    users,
		Posts:    posts,
		EmailTok: emailTok,
		Cfg:      cfg,
	}
	blogH := &handler.BlogHandler{
		Posts:      posts,
		Engagement: engagement,
		JWTSecret:  secret,
		SiteName:   cfg.SiteName,
		SiteDesc:   cfg.SiteIntro,
	}
	uploadH := &handler.UploadHandler{
		UploadDir: cfg.UploadDir,
		MaxBytes:  cfg.MaxUploadMB * 1024 * 1024,
		URLPrefix: "/uploads",
	}
	chatH := &handler.ChatHandler{
		Hub:       roomHub,
		JWTSecret: secret,
		Rooms:     rooms,
		Messages:  chatMsgs,
		Users:     users,
	}

	r.Static("/assets", "web/dist/assets")
	r.Static("/static", "web/static")
	r.Static("/uploads", cfg.UploadDir)

	html := func(name string) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.File("web/static/" + name)
		}
	}

	protected := r.Group("")
	protected.Use(middleware.RequireAuthHTML(secret))
	{
		protected.GET("/chat", html("chat.html"))
	}

	api := r.Group("/api")
	{
		api.GET("/site", handler.SiteInfo(cfg, posts))
		api.POST("/register", authH.Register)
		api.POST("/login", authH.Login)
		api.GET("/posts", blogH.ListPublished)
		api.GET("/posts/slug/:slug", blogH.GetBySlug)
		api.GET("/posts/:id/comments", blogH.ListComments)
		api.POST("/posts/:id/view", blogH.RecordView)
		api.GET("/posts/:id", blogH.GetByID)
		api.GET("/users/:id/profile", profileH.PublicProfile)
		api.GET("/profile/email/verify", profileH.VerifyEmailChange)
		api.POST("/profile/email/verify", profileH.VerifyEmailChange)

		authz := api.Group("")
		authz.Use(middleware.JWTAuth(secret))
		{
			authz.POST("/logout", authH.Logout)
			authz.GET("/me", profileH.Me)
			authz.PUT("/profile", profileH.Update)
			authz.PATCH("/profile/display-name", profileH.UpdateDisplayName)
			authz.POST("/profile/email/request", profileH.RequestEmailChange)
			authz.POST("/upload", uploadH.Upload)
			authz.GET("/my/posts", blogH.ListMine)
			authz.POST("/posts", blogH.Create)
			authz.PUT("/posts/:id", blogH.Update)
			authz.DELETE("/posts/:id", blogH.Delete)
			authz.POST("/posts/:id/like", blogH.ToggleLike)
			authz.POST("/posts/:id/comments", blogH.CreateComment)

			authz.GET("/users/search", chatH.SearchUsers)
			authz.GET("/rooms", chatH.ListRooms)
			authz.POST("/rooms/dm", chatH.CreateDM)
			authz.POST("/rooms/group", chatH.CreateGroup)
			authz.GET("/rooms/:id/messages", chatH.ListMessages)
			authz.POST("/rooms/:id/messages", chatH.PostMessageREST)
		}
	}

	r.GET("/ws/chat", chatH.HandleWebSocket)

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case strings.HasPrefix(path, "/api/"):
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		case strings.HasPrefix(path, "/assets/"):
			c.Status(http.StatusNotFound)
		case strings.HasPrefix(path, "/static/"):
			c.Status(http.StatusNotFound)
		case strings.HasPrefix(path, "/uploads/"):
			c.Status(http.StatusNotFound)
		case c.Request.Method == http.MethodGet && path != "/ws/chat" && path != "/chat":
			c.File("web/dist/index.html")
		default:
			c.Status(http.StatusNotFound)
		}
	})

	return r
}
