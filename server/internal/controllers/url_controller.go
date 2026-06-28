package controllers

import (
	"errors"
	"url-shortner/internal/services"
	"url-shortner/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type URLController struct {
	service *services.URLService
}

func NewURLController(service *services.URLService) *URLController {
	return &URLController{service: service}
}

type shortenRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (ctrl *URLController) Shorten(c *gin.Context) {
	var req shortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	userID := c.GetUint("userID")
	url, err := ctrl.service.Shorten(req.URL, userID)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Created(c, url)
}

func (ctrl *URLController) Redirect(c *gin.Context) {
	short := c.Param("short")

	url, err := ctrl.service.Resolve(short)
	if err != nil {
		response.NotFound(c, "short URL not found")
		return
	}

	c.Redirect(302, url.Original)
}

func (ctrl *URLController) ListAll(c *gin.Context) {
	userID := c.GetUint("userID")

	urls, err := ctrl.service.ListByUser(userID)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.OK(c, urls)
}

func (ctrl *URLController) Delete(c *gin.Context) {
	short := c.Param("short")
	userID := c.GetUint("userID")

	err := ctrl.service.Delete(short, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.NotFound(c, "short URL not found")
		return
	}
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.NoContent(c)
}
