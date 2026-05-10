package handlers

import (
	"file-share/models"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var uploadDir = "/app/uploads"

type UploadResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func UploadFile(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, UploadResponse{
				Code:    400,
				Message: "获取上传文件失败: " + err.Error(),
			})
			return
		}
		defer file.Close()

		if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
			if err := os.MkdirAll(uploadDir, 0755); err != nil {
				c.JSON(http.StatusInternalServerError, UploadResponse{
					Code:    500,
					Message: "创建上传目录失败: " + err.Error(),
				})
				return
			}
		}

		ext := filepath.Ext(header.Filename)
		storedName := uuid.New().String() + ext
		filePath := filepath.Join(uploadDir, storedName)

		dst, err := os.Create(filePath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, UploadResponse{
				Code:    500,
				Message: "创建文件失败: " + err.Error(),
			})
			return
		}
		defer dst.Close()

		written, err := io.Copy(dst, file)
		if err != nil {
			os.Remove(filePath)
			c.JSON(http.StatusInternalServerError, UploadResponse{
				Code:    500,
				Message: "保存文件失败: " + err.Error(),
			})
			return
		}

		fileType := header.Header.Get("Content-Type")
		if fileType == "" {
			fileType = "application/octet-stream"
		}

		fileRecord := models.File{
			FileName:   header.Filename,
			StoredName: storedName,
			FilePath:   filePath,
			FileSize:   written,
			FileType:   fileType,
			UploadTime: time.Now(),
		}

		if err := db.Create(&fileRecord).Error; err != nil {
			os.Remove(filePath)
			c.JSON(http.StatusInternalServerError, UploadResponse{
				Code:    500,
				Message: "保存文件记录失败: " + err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, UploadResponse{
			Code:    200,
			Message: "文件上传成功",
			Data: gin.H{
				"id":         fileRecord.ID,
				"file_name":  fileRecord.FileName,
				"stored_name": fileRecord.StoredName,
				"file_size":  fileRecord.FileSize,
				"file_type":  fileRecord.FileType,
				"upload_time": fileRecord.UploadTime.Format("2006-01-02 15:04:05"),
			},
		})
	}
}

func formatFileSize(size int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/float64(GB))
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/float64(MB))
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/float64(KB))
	default:
		return fmt.Sprintf("%d B", size)
	}
}

func getFileIcon(fileType string) string {
	if strings.HasPrefix(fileType, "image/") {
		return "🖼️"
	} else if strings.HasPrefix(fileType, "video/") {
		return "🎬"
	} else if strings.HasPrefix(fileType, "audio/") {
		return "🎵"
	} else if strings.HasPrefix(fileType, "application/pdf") {
		return "📄"
	} else if strings.Contains(fileType, "zip") || strings.Contains(fileType, "rar") || strings.Contains(fileType, "7z") {
		return "📦"
	} else if strings.Contains(fileType, "word") || strings.Contains(fileType, "document") {
		return "📝"
	} else if strings.Contains(fileType, "excel") || strings.Contains(fileType, "spreadsheet") {
		return "📊"
	} else if strings.Contains(fileType, "powerpoint") || strings.Contains(fileType, "presentation") {
		return "📽️"
	}
	return "📁"
}
