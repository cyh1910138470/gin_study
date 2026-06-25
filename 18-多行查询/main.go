package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql" // 导入驱动
)

var db *sql.DB //是一个连接池对象

func initDB() (err error) {
	// 数据库信息
	dsn := "root:root@tcp(127.0.0.1:3306)/test"
	// 连接数据库
	db, err = sql.Open("mysql", dsn) // 不会校验用户名和密码 只会校验参数是否正确提供
	if err != nil {
		return
	}
	// 真正去尝试连接数据库
	err = db.Ping()
	if err != nil {
		return
	}
	// 设置数据库最大连接数
	db.SetMaxOpenConns(10)
	return
}

func main() {
	err := initDB()
	if err != nil {
		fmt.Println("init DB error", err)
	}
	fmt.Println("连接数据库成功......")

	QueryMore(1)
}

// 查询多条
func QueryMore(n int) {
	type User struct {
		Name string
		Age  int
		ID   int
	}
	// 1.sql语句
	sqlStr := "select id, name, age from user where id > ?"
	// 2.执行
	rows, err := db.Query(sqlStr, n)
	if err != nil {
		fmt.Println("error")
	}
	// 3.回收连接池
	defer rows.Close()
	// 4.循环取值
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Age)
		fmt.Printf("%#v\n", u)
	}

}
