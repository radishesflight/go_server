package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// DatabaseBackupList 数据库备份列表
func DatabaseBackupList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "hello gin"})
}

// DatabaseBackupDetail 数据库备份详情
func DatabaseBackupDetail(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "hello gin"})
}

// DatabaseBackupCreate 创建数据库备份
func DatabaseBackupCreate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "hello gin"})
}

// DatabaseBackupUpdate 更新数据库备份
func DatabaseBackupUpdate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "hello gin"})
}

// DatabaseBackupDelete 删除数据库备份
func DatabaseBackupDelete(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "hello gin"})
}
