package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/login", Login)

	r.Run("127.0.0.1:8080")
}

func Login(c *gin.Context) {
	// 获取表单提交的数据
	// username := c.PostForm("username")
	// password := c.PostForm("password")

	// 获取默认表单提交的数据
	// username = c.DefaultPostForm("username", "admin")
	// password = c.DefaultPostForm("password", "admin")

	// 取不到值 第二个参数返回false
	// username, ok1 := c.GetPostForm("username")
	// password, ok2 := c.GetPostForm("password")
	// if !ok1 {
	// 	username = "admin"
	// }
	// if !ok2 {
	// 	password = "admin"
	// }

	// 获取所有参数 用于 x-www-form-urlencoded
	// if err := c.Request.ParseForm(); err != nil {
	// 	// 解析表单
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }
	// 如果不先解析表单 这里c.Request.PostForm拿不到数据
	// formdata := c.Request.PostForm
	// result := make(map[string]any)
	// for k, v := range formdata {
	// 	if len(v) == 1 {
	// 		result[k] = v[0]
	// 	} else {
	// 		result[k] = v
	// 	}
	// }

	//multipart/form-data（含文件上传）
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	formdata := c.Request.MultipartForm.Value
	fmt.Println("formdata++++++", formdata)
	result := map[string]any{}
	// 把获取到的formdata做一个转换 因为formdata 的类型是 url.Values，底层其实是 map[string][]string
	// 不管前端传的 username 是不是只有一个值，Go 为了安全（兼容多选框），统一把它塞进了一个数组（切片）里
	// 如果是多选框（比如兴趣标签 hobby），全部取 v[0] 会导致数据丢失，用户选了 3 个爱好，你只存了 1 个，这是严重的业务 Bug。if-else 判断就是为了区分这两种情况，保护多值数据不丢失。
	for key, value := range formdata {
		if len(value) == 1 {
			result[key] = value[0]
		} else {
			result[key] = value
		}
	}
	username := result["username"]
	password := result["password"]
	c.JSON(200, gin.H{
		"username": username,
		"password": password,
	})
}
