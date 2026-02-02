package controllers

import (
	"context"
	"go_practice/db/initializers"
	"go_practice/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreatePostHandler(c *gin.Context) {
	var post models.Post
	post.UserID = c.GetUint("user_id")
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db := initializers.InitDB()
	ctx := context.Background()
	if err := gorm.G[models.Post](db).Create(ctx, &post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"post": post})
}

func ListPostsHandler(c *gin.Context) {
	db := initializers.InitDB()
	ctx := context.Background()
	posts, err := gorm.G[models.Post](db).Where("user_id = ?", c.GetUint("user_id")).Find(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}
