package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/testjson1", TestJson1)
	r.GET("/testjson2", TestJson2)

	r.Run("127.0.0.1:8080")
}

func TestJson1(c *gin.Context) {
	// c.JSON(状态码:200, 数据:data)

	// 方法1 使用map
	data := map[string]any{
		"status": 0,
		"data": map[string]any{
			"name":    "kenshin1",
			"message": "success1 content",
		},
	}

	// 方法2 使用gin.H
	// gin.H 本质就是一个map[string]any{} 和方法1本质是一样的 简写
	data = gin.H{
		"status": 0,
		"data": gin.H{
			"name":    "kenshin2",
			"message": "success2 content",
		},
	}

	c.JSON(http.StatusOK, data)
}

func TestJson2(c *gin.Context) {

	// 方法3 直接返回结构体
	type Msg struct {
		Name string `json:"name"`
		// 如果要返回结构体 需要首字母大写
		Age int `json:"age"`
		// 如果前端需要小写 可以用 `json:"age"` 的形式去转为小写响应
		Message string `json:"message"`
	}

	var m1 = Msg{
		Name:    "kenshin3",
		Age:     18,
		Message: "message3",
	}

	c.JSON(200, m1)
}
