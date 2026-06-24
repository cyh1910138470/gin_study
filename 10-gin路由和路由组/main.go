package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	// 访问 /index的get请求 走这条处理逻辑
	r.GET("/index", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"method": "index GET",
		})
	})
	r.POST("/index", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"method": "index POST",
		})
	})
	r.DELETE("/index", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"method": "index DELETE",
		})
	})
	r.PUT("/index", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"method": "index PUT",
		})
	})

	r.Any("/user", func(c *gin.Context) {
		switch c.Request.Method {
		case "GET":
			c.JSON(200, gin.H{
				"method": "user GET",
			})
		case "POST":
			c.JSON(200, gin.H{
				"method": "user POST",
			})
		}
	})

	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"msg": "404 not found",
		})
	})

	// 不使用路由组写法
	// 视频的首页和详情页面
	// r.GET("/video/index", func(ctx *gin.Context) {})
	// r.GET("/video/home", func(ctx *gin.Context) {})
	// r.GET("/video/file", func(ctx *gin.Context) {})
	// 商城的首页和详情页面
	// r.GET("/shop/index", func(ctx *gin.Context) {})
	// r.GET("/shop/home", func(ctx *gin.Context) {})
	// r.GET("/shop/file", func(ctx *gin.Context) {})

	// 路由组写法
	videoGroup := r.Group("/video")
	{
		videoGroup.GET("/index", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"msg": "video index"}) })
		videoGroup.GET("/home", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"msg": "video home"}) })
		videoGroup.GET("/file", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"msg": "video file"}) })
	}

	shopGroup := r.Group("/shop")
	{
		shopGroup.GET("/index", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"msg": "shop index"}) })
		shopGroup.GET("/home", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"msg": "shop home"}) })
		shopGroup.GET("/file", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"msg": "shop file"}) })
	}

	r.Run(":8080")
}
