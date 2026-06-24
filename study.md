# 01-Gin框架init

初始化项目 go mod init <module name> 

下载并安装Gin go get -u github.com/gin-gonic/gin


# 02-静态文件

可以直接用r.Static("/assets", "./assets") 把整个文件夹暴露出去
前端可以直接拼接url访问静态资源

# 03-返回json格式数据
使用c.JSON(状态码:200, 数据:data) 返回数据
data有三种方法可以用 
{
    map[string]any{}

    gin.H{} 

    结构体(类似js对象)
}

# 04-获取querystring参数
前端params参数

# 05-获取postfomr参数
前端表单参数
获取全部参数的时候先解析表单 然后获取到表单数据 再进行一个转化 
for key, value := range formdata {
	if len(value) == 1 {
		result[key] = value[0]
	} else {
		result[key] = value
	}
}
如果不进行转化 会导致数据可能丢失 比如多选框

两种不同上传文件类型的上传获取全部参数方式
//multipart/form-data（含文件上传）
if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	return
}
formdata := c.Request.MultipartForm.Value

//获取所有参数 用于 x-www-form-urlencoded
if err := c.Request.ParseForm(); err != nil {
	// 解析表单
	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	return
}

# 06-获取路径参数

# 07-gin绑定参数

err := c.ShouldBind(&u)

c是gin的上下文 绑定可以根据请求的类型去进行对应的映射


# 08-文件上传
f, err := c.FormFile("file1") //单个文件获取办法

form, err := c.MultipartForm() //多个文件获取办法

files := form.File["filename"]
files 长这样[0x138938900c0 0x1389380f500] 用的时候就需要循环
for index, fileValue := range files {
    拼接存储地址
    拿到fileValue和存储地址直接存
}

# 09-重定向

# 10-gin路由和路由组
// 路由组写法
videoGroup := r.Group("/video")
videoGroup.GET("/index", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"msg": "video index"}) })

# 11-中间件
中间件比如登录认证 权限校验 数据分页 记录日志 耗时统计等
中间件里面 启用协程的时候 不能使用原始的上下文 c *gin.Context 必须使用只读副本c.Copy()

# 12-GORM连接mysql基本连接
安装 
go get -u gorm.io/gorm
go get -u gorm.io/driver/mysql

连接数据库 	dsn := "root:root@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

断连 	sqlDB, err := db.DB()
defer sqlDB.Close()

增 	u1 := UserInfo{
		ID:     1,
		Name:   "kenshin",
		Gender: "man",
		Hobby:  "talk",
	}
	db.Create(&u1)

删  db.Delete(&u)
改 	db.Model(&u).Update("hobby", "彩票")
查 	var u UserInfo db.First(&u) // 查询表中的第一条数据
