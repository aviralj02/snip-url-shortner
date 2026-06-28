package routes

import (
	"url-shortner/internal/controllers"

	"github.com/gin-gonic/gin"
)

func registerURLRoutes(rg *gin.RouterGroup, ctrl *controllers.URLController, authMiddleware gin.HandlerFunc) {
	urls := rg.Group("/urls", authMiddleware)

	urls.POST("", ctrl.Shorten)
	urls.GET("", ctrl.ListAll)
	urls.DELETE("/:short", ctrl.Delete)
}
