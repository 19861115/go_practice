package controllers

import (
	"context"
	"go_practice/internal"
	"go_practice/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateUserHandler(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db := internal.InitDB()
	ctx := context.Background()
	if err := gorm.G[models.User](db).Create(ctx, &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	token, err := internal.GenerateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate access token"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"user":  user,
		"token": token,
	})
}

func GetUserHandler(c *gin.Context) {
	id := c.Param("id")
	db := internal.InitDB()
	ctx := context.Background()
	if user, err := gorm.G[models.User](db).Where("id = ?", id).First(ctx); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
	} else {
		c.JSON(http.StatusOK, user)
	}
}

func DeleteUserHandler(c *gin.Context) {
	id := c.Param("id")
	db := internal.InitDB()
	ctx := context.Background()
	if _, err := gorm.G[models.User](db).Where("id = ?", id).Delete(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
	}
}
