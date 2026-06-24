package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/querystring", QueryString)

	r.GET("/queryall", Queryall)

	r.Run("127.0.0.1:8080")
}

func QueryString(c *gin.Context) {
	// 获取浏览器发送请求携带的query参数
	name := c.Query("name")
	age := c.Query("age")
	// c.DefaultQuery 取值取不到就用默认的值
	message := c.DefaultQuery("message", "messageDefault")
	// c.GetQuery 取不到值 第二个参数返回false
	sex, ok := c.GetQuery("cannotget") //
	if !ok {
		sex = "男"
	}
	c.JSON(http.StatusOK, gin.H{
		"name":    name,
		"age":     age,
		"message": message,
		"sex":     sex,
	})
}

func Queryall(c *gin.Context) {
	allParams := c.Request.URL.Query()
	name := allParams["name"]
	age := allParams["age"]
	fmt.Println("allParams++++")

	c.JSON(200, gin.H{
		"name": name,
		"age":  age,
	})
}
