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

	QueryRow(2)
}

func QueryRow(n int) {
	// 1.写查询单条数据的sql语句
	sqlStr := "select id, name, age from user where id = ?"
	// 2.执行
	rowObj := db.QueryRow(sqlStr, n) // 从连接池里拿一个连接出去数据库查询单条记录
	// 3.拿到结果
	type User struct {
		id   int
		Name string
		Age  int
	}
	var u User
	// 必须对rowObj调用scan方法 因为这个方法会释放连接
	rowObj.Scan(&u.id, &u.Name, &u.Age)
	// 或者可以直接执行之后直接拿结果 链式调用
	// rowObj := db.QueryRow(sqlStr, 2).Scan(&u.id, &u.Name, &u.Age)
	// 4.打印结果
	fmt.Printf("%#v\n", u)
}
