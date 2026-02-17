package services

import (
	"fmt"
	"gin-quickstart/initializers"
	"gin-quickstart/models"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)



func UserLogin(email, password string) (string, error) {
	 
  	var userFound models.User

	if err := initializers.DB.Where("email = ?", email).First(&userFound).Error; err != nil {
		return "", err
	}
	
	if err := bcrypt.CompareHashAndPassword([]byte(userFound.Password), []byte(password)); err != nil {
		return "", err
	}

	generateToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userFound.ID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	token, err := generateToken.SignedString([]byte(os.Getenv("SECRET_KEY")))
	if err != nil {
		return "", err
	}

	return token, nil

}

func UserRegister(username, email, password string) (models.User, error) {

	var userFound models.User
	if err := initializers.DB.Where("email = ?", email).First(&userFound).Error; err == nil {
		return models.User{}, fmt.Errorf("Email already exists")
	}

	
	// if user found, it means email already exists
	if(userFound.ID != 0){
		return models.User{}, fmt.Errorf("Email already exists")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Username: username,
		Email: email,
		Password: string(passwordHash),
	}

	if err := initializers.DB.Create(&user).Error; err != nil {
		return models.User{}, err
	}

	return user, nil
}

func HashPassword(password string) (string, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(passwordHash), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}