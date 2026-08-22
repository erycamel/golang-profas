package routes

import (
	"profas/internal/middlewares"
	authCtrl "profas/internal/modules/auth/controllers"

	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	authController := authCtrl.New()

	guestGroup := router.Group("/api/v1/auth")
	guestGroup.Use(middlewares.IsGuest())
	{
		// guestGroup.POST("/register", authController.HandleRegister)
		// guestGroup.POST("/login", authController.HandleLogin)
	}

	authGroup := router.Group("/api/v1/auth")
	authGroup.Use(middlewares.IsAuth())
	{
		authGroup.POST("/token/refresh", authController.HandleRefresh)
		// authGroup.GET("/user", authController.User)
	}
}
