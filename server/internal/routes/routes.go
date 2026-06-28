package routes

import (
	"net/http"
	"url-shortner/internal/controllers"

	"github.com/gin-gonic/gin"
)

type Params struct {
	AuthController *controllers.AuthController
	URLController  *controllers.URLController
	AuthMiddleware gin.HandlerFunc
}

func Register(router *gin.Engine, p Params) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Public redirect — no auth needed, anyone can follow a short link.
	router.GET("/:short", p.URLController.Redirect)

	api := router.Group("/api/v1")
	registerAuthRoutes(api, p.AuthController, p.AuthMiddleware)
	registerURLRoutes(api, p.URLController, p.AuthMiddleware)
}
