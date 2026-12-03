package main

import (
	"strings"

	"github.com/gin-gonic/gin"
)


func main () {

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{	"message": "Hi, there!"})
	})

	router.GET("/helo/:name", func(c *gin.Context) {
		name := c.Param("name")

		
		greeting := "hello, " + name

		loud := c.DefaultQuery("loud", "false")

		if loud == "true" {
			greeting = strings.ToUpper(greeting)
		}

		c.JSON(200, gin.H{"message" : greeting})

	})

	err := router.Run(":8080")
	if err != nil {
		println("the router encountered an error while processing \n", err)
	}
}