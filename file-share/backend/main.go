package main

import (
	"file-share/handlers"
	"file-share/models"
	"fmt"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

func initDB() (*gorm.DB, error) {
	dsn := "root:root123@tcp(mysql:3306)/file_share_db?charset=utf8mb4&parseTime=True&loc=Local"
	
	var database *gorm.DB
	var err error
	
	for i := 0; i < 30; i++ {
		database, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("等待MySQL启动... (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %v", err)
	}
	
	return database, nil
}

func createTableSQL() string {
	return `
CREATE TABLE IF NOT EXISTS files (
	id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
	file_name VARCHAR(255) NOT NULL COMMENT '原始文件名',
	stored_name VARCHAR(255) NOT NULL UNIQUE COMMENT '存储文件名(UUID)',
	file_path VARCHAR(500) NOT NULL COMMENT '文件存储路径',
	file_size BIGINT NOT NULL COMMENT '文件大小(字节)',
	file_type VARCHAR(100) COMMENT '文件MIME类型',
	upload_time DATETIME NOT NULL COMMENT '上传时间',
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_upload_time (upload_time),
	INDEX idx_file_name (file_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文件信息表';
`
}

func createTables(db *gorm.DB) error {
	result := db.Exec(createTableSQL())
	if result.Error != nil {
		return fmt.Errorf("创建表失败: %v", result.Error)
	}
	
	log.Println("数据库表创建成功")
	return nil
}

func createDatabase() error {
	dsn := "root:root123@tcp(mysql:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	
	var database *gorm.DB
	var err error
	
	for i := 0; i < 30; i++ {
		database, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("等待MySQL启动... (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	
	if err != nil {
		return fmt.Errorf("连接MySQL失败: %v", err)
	}
	
	result := database.Exec("CREATE DATABASE IF NOT EXISTS file_share_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	if result.Error != nil {
		return fmt.Errorf("创建数据库失败: %v", result.Error)
	}
	
	log.Println("数据库 file_share_db 创建成功")
	
	sqlDB, err := database.DB()
	if err == nil {
		sqlDB.Close()
	}
	
	return nil
}

func main() {
	if err := createDatabase(); err != nil {
		log.Fatalf("创建数据库失败: %v", err)
	}
	
	var err error
	db, err = initDB()
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	
	if err := createTables(db); err != nil {
		log.Fatalf("创建表失败: %v", err)
	}
	
	_ = models.File{}
	
	r := gin.Default()
	
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	
	api := r.Group("/api/file")
	{
		api.POST("/upload", handlers.UploadFile(db))
		api.GET("/list", handlers.ListFiles(db))
		api.POST("/delete", handlers.DeleteFile(db))
	}
	
	r.Static("/uploads", "/app/uploads")
	
	log.Println("服务器启动在端口 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
