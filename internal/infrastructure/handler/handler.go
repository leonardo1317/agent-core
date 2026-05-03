package handler

import "github.com/gin-gonic/gin"

type BaseHandler interface {
	RegisterRoutes(router *gin.Engine)
}
