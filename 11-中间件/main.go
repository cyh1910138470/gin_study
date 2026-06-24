package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	// r.Use(m1, m2, authMiddleware(true)) // 全局注册中间件函数 后续就不用注册了

	// 也可以在路由分组的时候 进行注册中间件操作
	homeGroup := r.Group("/home", m1, authMiddleware(true))
	homeGroup.GET("/index", HomeHandler)

	r.Run(":8080")
}

func m1(c *gin.Context) {
	start := time.Now()
	fmt.Println("中间件过滤.....")
	// c.Next() //调用后续的处理函数 处理完了再回来继续执行后续的代码
	cost := time.Since(start)
	fmt.Println("m1 out cost time ", cost)
	// c.Abort() //阻止调用后续的处理函数
}

func m2(c *gin.Context) {
	fmt.Println("m2 in.....")
	// c.Next() //调用后续的处理函数 处理完了再回来继续执行后续的代码
}

func authMiddleware(doCheck bool) gin.HandlerFunc {
	// 连接数据库
	// 其他准备工作
	return func(c *gin.Context) {
		c.Set("testname", "kenshin")
		isLogin := true
		if doCheck {
			// 判断是否登录
			// 登录next 没登陆abort
			if isLogin {
				fmt.Println("确认登录 继续操作")
				c.Next()
			} else {
				fmt.Println("没有登录 请先登录")
				c.Abort()
			}
		} else {
			// 直接放行
			c.Next()
		}
	}
}

func HomeHandler(c *gin.Context) {
	data, ok := c.Get("testname")
	if !ok {
		fmt.Println("error", ok)
	}
	fmt.Println("处理主函数.....", data)
	time.Sleep(1 * time.Second)
	c.JSON(200, gin.H{
		"msg": "ok",
	})
}
