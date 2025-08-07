package main

import "github.com/gin-gonic/gin"

import "net/http"


func main() {
	router := gin.Default()
	router.GET("/healthcheck", func (c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})


	router.Run()
}