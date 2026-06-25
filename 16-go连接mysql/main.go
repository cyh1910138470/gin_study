package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql" // 导入驱动
)

func main() {
	// 数据库信息
	dsn := "root:root@tcp(127.0.0.1:3306)/test"
	// 连接数据库
	db, err := sql.Open("mysql", dsn) // 不会校验用户名和密码 只会校验参数是否正确提供
	if err != nil {
		fmt.Printf("open %s failed, err:%v\n", dsn, err)
		return
	}
	// 真正去尝试连接数据库
	if err := db.Ping(); err != nil {
		fmt.Printf("连接失败: %v\n", err) // 这里会报错“Unknown database 'test1'”
		return
	}
	fmt.Println("连接数据库成功......")
}
