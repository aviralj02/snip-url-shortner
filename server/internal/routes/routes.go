package routes

import (
	"net/http"
	"url-shortner/internal/controllers"

	"github.com/gin-gonic/gin"
)

type Params struct {
	URLController *controllers.URLController
}

func Register(router *gin.Engine, p Params) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// redirect shortcodes at the root
	router.GET("/:short", p.URLController.Redirect)

	api := router.Group("/api/v1")
	registerURLRoutes(api, p.URLController)
}

func registerURLRoutes(rg *gin.RouterGroup, ctrl *controllers.URLController) {
	urls := rg.Group("/urls")

	urls.POST("", ctrl.Shorten)
	urls.GET("", ctrl.ListAll)
	urls.DELETE("/:short", ctrl.Delete)
}
