package config

import (
	"github.com/leonardo1317/agent-core/internal/infrastructure/handler"
	"github.com/leonardo1317/agent-core/internal/infrastructure/handler/middleware"

	"github.com/gin-gonic/gin"
)

type HttpServer interface {
	Run(port string)
}

type ginServer struct {
	router   *gin.Engine
	handlers []handler.BaseHandler
}

func NewHttpServer(handlers ...handler.BaseHandler) HttpServer {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.ErrorMiddleware())
	server := &ginServer{
		router:   router,
		handlers: handlers,
	}
	
	server.registerRoutes()
	return server
}

func (server *ginServer) registerRoutes() {
	for _, handler := range server.handlers {
		handler.RegisterRoutes(server.router)
	}
}

func (server *ginServer) Run(port string) {
	server.router.Run(":" + port)
}
