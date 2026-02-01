package main

import (
	"go_practice/controllers"
	"go_practice/internal"
	"go_practice/models"

	"github.com/gin-gonic/gin"
)

func main() {
	db := internal.InitDB()
	db.AutoMigrate(&models.User{})

	r := gin.Default()
	r.POST("/sign_up", controllers.CreateUserHandler)
	r.POST("/sign_in", controllers.SignInHandler)
	r.GET("/users/:id", controllers.GetUserHandler)
	r.DELETE("/users/:id", controllers.DeleteUserHandler)
	r.Run()
}
