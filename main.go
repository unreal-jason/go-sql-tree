package main

import (
	"go-sql-tree/controllers"
	"go-sql-tree/middleware"
	"go-sql-tree/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 初始化数据库 - 使用文件数据库
	db, err := gorm.Open(sqlite.Open("sql_tree.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	// 自动迁移
	db.AutoMigrate(&models.User{}, &models.Order{}, &models.SqlNode{})

	// 初始化SQL追踪器
	sqlTracker := middleware.NewSQLTracker()
	db.Callback().Query().Register("sql_tracker_query", sqlTracker.QueryCallback)
	db.Callback().Create().Register("sql_tracker_create", sqlTracker.CreateCallback)
	db.Callback().Update().Register("sql_tracker_update", sqlTracker.UpdateCallback)
	db.Callback().Delete().Register("sql_tracker_delete", sqlTracker.DeleteCallback)

	// 设置GORM实例
	models.DB = db

	// 初始化Gin
	r := gin.Default()

	// 静态文件服务
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// 路由
	r.GET("/", controllers.Index)
	r.GET("/api/sql-tree", controllers.GetSQLTree)
	r.GET("/api/demo", controllers.RunDemo)
	r.GET("/api/clear", controllers.ClearSQLNodes)

	// 启动服务器
	r.Run(":8080")
}