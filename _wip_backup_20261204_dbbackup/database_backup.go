package router

import (
	"go_server/internal/handler"
	"github.com/gin-gonic/gin"
)

// DatabaseBackupRoutes 数据库备份路由
func DatabaseBackupRoutes(rg *gin.RouterGroup) {
	// 数据库备份
	databaseBackup := rg.Group("/database_backup")
	{
		databaseBackup.GET("/list", handler.DatabaseBackupList)
		databaseBackup.GET("/:id", handler.DatabaseBackupDetail)
		databaseBackup.POST("/create", handler.DatabaseBackupCreate)
		databaseBackup.PUT("/update", handler.DatabaseBackupUpdate)
		databaseBackup.DELETE("/delete", handler.DatabaseBackupDelete)
	}
}