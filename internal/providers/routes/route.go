package routes

import (
	"github.com/gin-gonic/gin"
	homeRoutes "profas/internal/modules/home/routes"
	userRoutes "profas/internal/modules/user/routes"
)

func RegisterRoutes(router *gin.Engine) {
	homeRoutes.Routes(router)
	userRoutes.Routes(router)
}