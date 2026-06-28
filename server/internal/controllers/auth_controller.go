package controllers

import (
	"net/http"
	"url-shortner/internal/services"
	"url-shortner/pkg/response"

	"github.com/gin-gonic/gin"
)

const cookieName = "token"
const cookieTTL = 60 * 60 * 24 // 24 hours

type AuthController struct {
	service      *services.AuthService
	cookieSecure bool
}

func NewAuthController(service *services.AuthService, cookieSecure bool) *AuthController {
	return &AuthController{service: service, cookieSecure: cookieSecure}
}

type authRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (ctrl *AuthController) setCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(cookieName, token, cookieTTL, "/", "", ctrl.cookieSecure, true)
}

func (ctrl *AuthController) clearCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(cookieName, "", -1, "/", "", ctrl.cookieSecure, true)
}

func (ctrl *AuthController) Register(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	user, token, err := ctrl.service.Register(req.Email, req.Password)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	ctrl.setCookie(c, token)
	response.Created(c, user)
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	user, token, err := ctrl.service.Login(req.Email, req.Password)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	ctrl.setCookie(c, token)
	response.OK(c, user)
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	ctrl.clearCookie(c)
	response.NoContent(c)
}

func (ctrl *AuthController) Me(c *gin.Context) {
	response.OK(c, gin.H{
		"id":    c.GetUint("userID"),
		"email": c.GetString("email"),
	})
}
