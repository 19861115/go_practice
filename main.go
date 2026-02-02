package main

import (
	"go_practice/api/controllers"
	"go_practice/api/middleware"
	"go_practice/db/initializers"
	"go_practice/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
	db := initializers.InitDB()
	db.AutoMigrate(&models.User{})

	r := gin.Default()
	r.POST("/sign_up", controllers.CreateUserHandler)
	r.POST("/sign_in", controllers.SignInHandler)

	auth := r.Group("/").Use(middleware.AuthMiddleware())
	{
		auth.GET("/users/:id", controllers.GetUserHandler)
		auth.DELETE("/users/:id", controllers.DeleteUserHandler)
	}
	r.Run()
}
