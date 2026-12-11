package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type user struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// Create User


func UserCreate(c *gin.Context) {
	var userType user
	
	if err := c.ShouldBindJSON(&userType); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error" : err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "User Created",
			"data" : gin.H{
				"Name" : userType.Name,
				"Email": userType.Email,
			},
		})
}

// get single user

// func GetUser (c *gin.Context) {

// }