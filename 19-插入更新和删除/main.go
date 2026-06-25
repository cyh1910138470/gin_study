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
	// insert()
	// update(998, 190)
	deleteRow(195)
}

func insert() {
	// 1.写sql语句
	for i := 3; i < 100; i++ {
		sql := fmt.Sprintf(`insert into user(name, age) values ("kenshin%d", %d)`, i, i)
		// 2.执行sql语句
		ret, err := db.Exec(sql)
		if err != nil {
			fmt.Println("插入数据失败......")
		}
		// 如果是插入数据的操作 能够拿到插入数据的id ret.LastInsertId()
		id, err := ret.LastInsertId()
		if err != nil {
			fmt.Printf("获取id错误")
			return
		}
		fmt.Println("id:", id)
	}
}

func update(age int, id int) {
	// 1.写sql语句
	sqlStr := "update user set age = ? where id > ?"
	// 2.执行sql语句
	ret, err := db.Exec(sqlStr, age, id)
	if err != nil {
		fmt.Println("执行sql 报错", err)
		return
	}
	n, err := ret.RowsAffected() // 可以拿到影响多少行数据
	if err != nil {
		fmt.Println("获取id失败", err)
		return
	}
	fmt.Printf("更新了%d行", n)
}

func deleteRow(id int) {
	// 1.写sql语句
	sqlStr := "delete from user where id = ?"
	// 2.执行sql语句
	ret, err := db.Exec(sqlStr, id)
	if err != nil {
		fmt.Println("error", err)
	}
	// 3.获取影响的行
	n, err := ret.RowsAffected()
	fmt.Printf("删除了%d行:", n)
}
