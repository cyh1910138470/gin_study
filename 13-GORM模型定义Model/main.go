package main

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// 定义模型
type User struct {
	gorm.Model   // 内嵌gorm.Model
	Name         string
	Age          sql.NullInt64 `gorm:"column:user_age"` // 零值类型 把age改为user_age
	Birthday     *time.Time
	Email        string  `gorm:"type:varchar(100);unique_index"`
	Role         string  `gorm:"size:255"`        // 设置字段大小为255
	MemberNumber *string `gorm:"unique;not null"` // 设置会员号（member number）唯一并且不为空
	Num          int     `gorm:"AUTO_INCREMENT"`  // 设置 num 为自增类型
	Address      string  `gorm:"index:addr"`      // 给address字段创建名为addr的索引
	IgnoreMe     int     `gorm:"-"`               // 忽略本字段
}

type Animal struct {
	AnimalID int64 `gorm:"primary_key"`
	Name     string
	Age      int64
}

// 相当于当db.create(&Animal{})的时候 创建表名为这个return的内容
func (Animal) TableName() string {
	return "Animalself"
}

func main() {

	dsn := "root:root@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 禁用复数表名
		},
	})
	if err != nil {
		panic(err)
	}
	sqlDB, err := db.DB()
	defer sqlDB.Close()

	// 创建表

	db.AutoMigrate(&User{})
	db.AutoMigrate(&Animal{})

	// 指定表名
	db.Table("testname").AutoMigrate(&Animal{})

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
