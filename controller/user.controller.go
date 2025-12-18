package controllers

import (
	"context"
	"dev-fun-go/database"
	"dev-fun-go/models"
	"dev-fun-go/utils"
	"net/http"

	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "OK", "message": "Test Series API running"})
}

func Register(c *gin.Context) {
	var user models.User

	if err := c.BindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid requesetd payload"})
		return
	}

	hash, _ := utils.HashPassword(user.Password)
	user.Password = hash
	user.Role = "student"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	collection := database.DB.Collection("users")
	_, err := collection.InsertOne(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user create failed" + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "registration successfull"})
}

func Login(c *gin.Context) {
	var input, user models.User

	if err := c.BindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid requesetd payload"})
		return
	}

	collection := database.DB.Collection("users")
	err := collection.FindOne(context.TODO(), bson.M{"email": input.Email}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	if !utils.CheckPassword(user.Password, input.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid password or email"})
		return
	}

	token, _ := utils.GenerateToken(user.ID.String(), user.Role, user.Name)

	c.JSON(http.StatusOK, gin.H{"message": "login successfully", "token": token})

}
