package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	log.Println("Healthy")
	server := gin.Default()

	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "I'm healthy"})
	})

	server.Run(":8080")

}
