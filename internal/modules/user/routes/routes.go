package routes

import (
	"profas/internal/middlewares"
	userCtrl "profas/internal/modules/user/controllers"

	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	userController := userCtrl.New()

	guestGroup := router.Group("/api/v1/auth")
	guestGroup.Use(middlewares.IsGuest())
	{
		guestGroup.POST("/register", userController.HandleRegister)
		guestGroup.POST("/login", userController.HandleLogin)
	}

	authGroup := router.Group("/api/v1/auth")
	authGroup.Use(middlewares.IsAuth())
	{
		authGroup.POST("/token/refresh", userController.HandleRefresh)
		authGroup.GET("/user", userController.User)
	}
}
