package controllers

import (
	"gin-quickstart/initializers"
	"gin-quickstart/models"
	"gin-quickstart/models/inputs"
	"net/http"

	"gin-quickstart/services"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var authInput inputs.RegisterInput

	if err := c.ShouldBindJSON(&authInput); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var userFound models.User
	if err := initializers.DB.Where("email = ?", authInput.Email).First(&userFound).Error; err == nil {
		c.JSON(400, gin.H{"error": "Email already exists"})
		return
	}

	user, err := services.UserRegister(authInput.Username, authInput.Email, authInput.Password)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": user})
}

func Login(c *gin.Context) {
	var authInput inputs.LoginInput

	if err := c.ShouldBindJSON(&authInput); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	token, err := services.UserLogin(authInput.Email, authInput.Password)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid email or password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func GetUser(c *gin.Context) {
	user, _ := c.Get("user")

	c.JSON(http.StatusOK, gin.H{"data": user})
}