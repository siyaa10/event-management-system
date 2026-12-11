package main

import (
	"log"
	"net/http"

	"event-management-system/internal/database"
	"event-management-system/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	client, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message":  "Event Management API is running",
			"database": "connected",
		})
	})

	routes.RegisterRoutes(router, client)

	log.Println("Server running on :8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
