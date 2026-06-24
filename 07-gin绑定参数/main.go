package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/user", UserGet)

	r.POST("/user", UserPost)

	r.Run(":8080")
}

type UserInfo struct {
	// form 和 json 的tag
	UserName string `form:"username" json:"username"`
	PassWord string `form:"password" json:"password"`
}

func UserGet(c *gin.Context) {
	// 之前的做法 一个一个把获取到的参数取出来
	// username := c.Query("username")
	// password := c.Query("password")
	// user := UserInfo{
	// 	UserName: username,
	// 	PassWord: password,
	// }

	// 现在的做法 参数绑定
	var u UserInfo

	err := c.ShouldBind(&u)

	if err != nil {
		c.JSON(400, gin.H{
			"msg": "请求出错 参数问题",
		})
	}
	c.JSON(200, gin.H{
		"message": "ok",
		"status":  0,
		"data":    u,
	})
}

func UserPost(c *gin.Context) {
	var u UserInfo
	err := c.ShouldBind(&u)
	if err != nil {
		fmt.Println("error!")
		return
	}
	c.JSON(200, gin.H{
		"status": 0,
		"data":   u,
	})

}
