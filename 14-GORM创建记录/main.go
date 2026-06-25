package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 1.定义模型
type User struct {
	ID   int64
	Name *string `gorm:"default:NULL"`
	Age  int64   `gorm:"default:20"`
}

func main() {

	// 连接数据库
	dsn := "root:root@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	sqlDB, err := db.DB()
	defer sqlDB.Close()

	// 2.把模型与数据库中的表对应起来
	db.AutoMigrate(&User{})

	// 3.新增一条数据
	var u = User{Name: new(string)} // new(string) 指针 定义模型的时候带*
	// 这样可以把零值也带执行
	// gorm默认操作 空串忽略 0 "" false
	db.Debug().Create(&u)

	r := gin.Default()

	r.GET("/gorm", FuncModel)

	r.Run(":8080")
}

func FuncModel(c *gin.Context) {
	c.JSON(200, gin.H{
		"msg":  "ok",
		"data": []any{},
	})
}
