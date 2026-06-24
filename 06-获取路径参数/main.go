package main

import "github.com/gin-gonic/gin"

func main() {

	r := gin.Default()

	r.GET("/url/:name/:age", GetUrlParams)

	r.Run("127.0.0.1:8080")
}

func GetUrlParams(c *gin.Context) {
	name := c.Param("name")
	age := c.Param("age")
	c.JSON(200, gin.H{
		"name": name,
		"age":  age,
	})
}
