package main

import (
	"api/internal/controller"
	"api/internal/models"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)


func main () {
	//DB connection
	dbConnection := "host=db user=postgres password=postgresaja dbname=katalogdb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dbConnection), &gorm.Config{})
	if err != nil {
		panic("Failed to Connect to Database")
	}

	fmt.Println("Pool Success ✅")

	// DB migrate

	db.AutoMigrate(
		&models.User{}, 
		&models.Seller{}, 
		&models.Product{}, 
		&models.Product_Catalog{}, 
		&models.Cart{}, 
		&models.Wallet{},
	)

	models.CreateUser(db)

	
	//Set Up Router

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "✅ Welcome to Katalog Backend Server!",
		})
	})


	router.POST("/user/createUser", controller.UserCreate)

	// Server Run

	err = router.Run(":8080")
	if err != nil {
		log.Fatalf("⛔ something went wrong %v", err)
	}

}