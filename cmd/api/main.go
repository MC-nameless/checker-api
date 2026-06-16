package main

import (
	"log"

	"mc-central-api/internal/config"
	"mc-central-api/internal/handler"
	"mc-central-api/internal/repository"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.InitConfig()

	repository.InitDB()
	log.Println("数据库初始化成功")

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.Use(cors.Default())

	api := r.Group("/api")
	{
		api.GET("/ping", handler.PingController)
	}

	log.Printf("主控 API 服务启动成功，监听端口 %s\n", config.ServerPort)
	if err := r.Run(config.ServerPort); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
