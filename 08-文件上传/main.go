package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/filesingle", FileSingle)
	r.POST("/filemore", FileMore)

	r.Run(":8080")
}

func FileSingle(c *gin.Context) {
	// 从请求中读取文件
	f, err := c.FormFile("file1") //单个文件获取办法
	if err != nil {
		c.JSON(500, gin.H{
			"msg": err.Error(),
		})
	} else {
		// 将读取到的文件 保存到本地 单个文件写法
		// 写保存文件的路径
		dst := fmt.Sprintf("./assets/%s", f.Filename)
		// dst := path.Join("./assets/s%", f.Filename)
		c.SaveUploadedFile(f, dst)
		c.JSON(200, gin.H{
			"status": "ok",
		})

	}

}

func FileMore(c *gin.Context) {
	form, err := c.MultipartForm() //多个文件获取办法
	if err != nil {
		c.JSON(500, gin.H{
			"msg": err.Error(),
		})
	} else {
		// 将读取到的文件 保存到本地 多个文件写法
		// 写保存文件的路径
		files := form.File["file1"]
		if len(files) == 0 {
			c.JSON(400, gin.H{"msg": "没有上传任何文件"})
			return
		}

		for _, value := range files {
			dst := fmt.Sprintf("./assets/%s", value.Filename)
			c.SaveUploadedFile(value, dst)
		}
		c.JSON(200, gin.H{
			"status": "ok",
		})

	}

}
