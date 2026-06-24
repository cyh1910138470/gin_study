package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/hello", Hello)

	r.Run("127.0.0.1:8080")
}

func Hello(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": 0,
		"data": map[string]any{
			"name": "kenshin",
		},
	})
}
