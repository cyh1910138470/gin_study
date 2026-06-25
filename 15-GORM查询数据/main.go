package main

import (
	public "gostudy/00-public"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 1.定义模型
type User struct {
	gorm.Model
	Name string `gorm:"default:NULL"`
	Age  int64  `gorm:"default:20"`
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
	// var u1 = User{Name: "kenshin1"}
	// var u2 = User{Name: "kenshin2"}
	// db.Create(&u1)
	// db.Create(&u2)

	// 4.查询
	// var user User

	// 查询第一行数据
	// db.Debug().First(&user)
	// fmt.Printf("%#v\n", user)

	// 查询这个表内的所有数据
	// var users []User
	// db.Debug().Find(&users)
	// fmt.Printf("%#v\n", users) //打印太麻烦了 用json打印出来方便看

	// 查询指定的某条记录(仅当主键为整型时可以用)
	// var user User
	// db.Debug().First(&user, 23)

	// 查找某个字段值为具体值的数据
	// var user User
	// db.Debug().Where("name = ?", "kenshin17").Last(&user)

	// 主键的切片
	// var users []User
	// db.Where([]int64{20, 21, 22}).Find(&users)
	// public.Printer(users)

	//FirstOrInit
	var user User
	// db.FirstOrInit(&user, db.Where("name = ?", "kenshin119"))
	db.FirstOrInit(&user, User{Name: "kenshin119"})
	public.Printer(user)
}
