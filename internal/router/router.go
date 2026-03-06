package router

import (
	"github.com/Kohaku233/kohaku_backend_go/config"
	"github.com/Kohaku233/kohaku_backend_go/internal/handler"
	"github.com/Kohaku233/kohaku_backend_go/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	if config.AppConfig.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.Static("/uploads", config.AppConfig.Upload.SavePath)

	authHandler := handler.NewAuthHandler()
	postHandler := handler.NewPostHandler()
	categoryHandler := handler.NewCategoryHandler()
	tagHandler := handler.NewTagHandler()
	uploadHandler := handler.NewUploadHandler()

	api := r.Group("/api/v1")
	{
		// public: auth
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// public: read posts/categories/tags
		api.GET("/posts", postHandler.ListPublished)
		api.GET("/posts/slug/:slug", postHandler.GetBySlug)
		api.GET("/categories", categoryHandler.List)
		api.GET("/categories/:id", categoryHandler.GetByID)
		api.GET("/tags", tagHandler.List)
		api.GET("/tags/:id", tagHandler.GetByID)

		// protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthRequired())
		{
			// profile
			protected.GET("/profile", authHandler.GetProfile)
			protected.PUT("/profile", authHandler.UpdateProfile)
			protected.PUT("/profile/password", authHandler.ChangePassword)

			// posts management
			protected.POST("/posts", postHandler.Create)
			protected.GET("/posts/all", postHandler.List)
			protected.GET("/posts/:id", postHandler.GetByID)
			protected.PUT("/posts/:id", postHandler.Update)
			protected.DELETE("/posts/:id", postHandler.Delete)

			// categories management
			protected.POST("/categories", categoryHandler.Create)
			protected.GET("/categories/all", categoryHandler.ListAll)
			protected.PUT("/categories/:id", categoryHandler.Update)
			protected.DELETE("/categories/:id", categoryHandler.Delete)

			// tags management
			protected.POST("/tags", tagHandler.Create)
			protected.PUT("/tags/:id", tagHandler.Update)
			protected.DELETE("/tags/:id", tagHandler.Delete)

			// upload
			protected.POST("/upload", uploadHandler.UploadImage)
		}
	}

	return r
}
