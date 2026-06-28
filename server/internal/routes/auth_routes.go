package routes

import (
	"url-shortner/internal/controllers"

	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(rg *gin.RouterGroup, ctrl *controllers.AuthController, authMiddleware gin.HandlerFunc) {
	auth := rg.Group("/auth")

	auth.POST("/register", ctrl.Register)
	auth.POST("/login", ctrl.Login)
	auth.POST("/logout", ctrl.Logout)
	auth.GET("/me", authMiddleware, ctrl.Me)
}
