package repository

import (
	"log"
	"time"

	"mc-central-api/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("mcsrv_stats.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	err = DB.AutoMigrate(&models.ServerStat{})
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
}

func RecordQuery(ip string) {
	var stat models.ServerStat
	result := DB.Where("server_ip = ?", ip).First(&stat)

	if result.Error != nil {
		DB.Create(&models.ServerStat{ServerIP: ip, LastQueriedAt: time.Now()})
	} else {
		stat.QueryCount++
		stat.LastQueriedAt = time.Now()
		DB.Save(&stat)
	}
}
