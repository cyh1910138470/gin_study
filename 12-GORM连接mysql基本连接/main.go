package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type UserInfo struct {
	ID     int
	Name   string
	Gender string
	Hobby  string
}

func main() {
	dsn := "root:root@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("连接数据库失败")
	}
	fmt.Println("数据库连接成功......")

	// 断开数据库连接
	sqlDB, err := db.DB()
	defer sqlDB.Close()

	// 创建标 自动迁移 （把结构体和数据表进行对应）
	db.AutoMigrate(&UserInfo{})

	// 1.创建数据行
	u1 := UserInfo{
		ID:     1,
		Name:   "kenshin",
		Gender: "man",
		Hobby:  "talk",
	}
	db.Create(&u1)

	// 2.查询
	var u UserInfo
	db.First(&u) // 查询表中的第一条数据
	fmt.Printf("%#v\n", u)
	// 3.更新
	db.Model(&u).Update("hobby", "彩票")
	// 4.删除
	db.Delete(&u)
}
