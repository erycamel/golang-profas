package routes

import (
	authRoutes "profas/internal/modules/auth/routes"
	homeRoutes "profas/internal/modules/home/routes"
	userRoutes "profas/internal/modules/user/routes"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	homeRoutes.Routes(router)
	userRoutes.Routes(router)
	authRoutes.Routes(router)
}
