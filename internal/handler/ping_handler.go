package handler

import (
	"net/http"

	"mc-central-api/internal/repository"
	"mc-central-api/internal/service"

	"github.com/gin-gonic/gin"
)

// PingController 处理 /api/ping 路由
func PingController(c *gin.Context) {
	targetIP := c.Query("ip")
	edition := c.DefaultQuery("edition", "java")

	if targetIP == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数 ip 不能为空"})
		return
	}

	go repository.RecordQuery(targetIP)
	response := service.FetchAllNodes(targetIP, edition)
	c.JSON(http.StatusOK, response)
}
