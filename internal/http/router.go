package http

import (
	"github.com/Kohaku233/kohaku_backend_go/internal/config"
	"github.com/Kohaku233/kohaku_backend_go/internal/service"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg config.Config, posts *service.PostService, imports *service.ImportService) *gin.Engine {
	gin.SetMode(cfg.GinMode)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), CORS(cfg.CORSAllowOrigins))

	handler := NewHandler(posts, imports)

	router.GET("/healthz", handler.Healthz)

	api := router.Group("/api/v1")
	{
		api.GET("/posts", handler.ListPublicPosts)
		api.GET("/posts/:slug", handler.GetPublicPost)
		api.GET("/categories", handler.ListCategories)
		api.GET("/tags", handler.ListTags)
	}

	admin := api.Group("/admin")
	admin.Use(AdminAuth(cfg.AdminToken))
	{
		admin.GET("/posts", handler.ListAdminPosts)
		admin.GET("/posts/:id", handler.GetAdminPost)
		admin.POST("/posts", handler.CreatePost)
		admin.PUT("/posts/:id", handler.UpdatePost)
		admin.DELETE("/posts/:id", handler.DeletePost)
		admin.POST("/imports/markdown", handler.ImportMarkdown)
	}

	return router
}
