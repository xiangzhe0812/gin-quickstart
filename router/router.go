package router

import (
	"gin-quickstart/controllers"
	"gin-quickstart/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()
	router.Use(middlewares.CORSMiddleware())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.POST("/auth/signup", controllers.Register)
	router.POST("/auth/login", controllers.Login)
	router.GET("/user", middlewares.RequireAuth, controllers.GetUser)
	return router
}