package server

import (
	"context"
	"net/http"
	"url-shortner/internal/config"
	"url-shortner/internal/controllers"
	"url-shortner/internal/middleware"
	"url-shortner/internal/routes"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Server struct {
	http *http.Server
	log  *zap.Logger
}

type Params struct {
	Config        *config.Config
	Log           *zap.Logger
	URLController *controllers.URLController
}

func New(p Params) *Server {
	if p.Config.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(middleware.Recovery(p.Log))
	router.Use(middleware.Logger(p.Log))
	router.Use(middleware.CORS())

	routes.Register(router, routes.Params{URLController: p.URLController})

	return &Server{
		http: &http.Server{
			Addr:    ":" + p.Config.AppPort,
			Handler: router,
		},
		log: p.Log,
	}
}

func (s *Server) Start() error {
	s.log.Info("server starting", zap.String("addr", s.http.Addr))
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("server shutting down")
	return s.http.Shutdown(ctx)
}
