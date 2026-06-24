package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	r.GET("/index", func(c *gin.Context) {
		c.Redirect(301, "http://www.baidu.com")
	})
	r.GET("/a", func(c *gin.Context) {
		// 跳转到b对应的路由处理函数
		c.Request.URL.Path = "/b"
		r.HandleContext(c)
	})
	r.GET("/b", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "b",
		})
	})
	r.Run(":8080")
}
