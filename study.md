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

