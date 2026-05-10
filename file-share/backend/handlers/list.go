package handlers

import (
	"file-share/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ListResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type FileListItem struct {
	ID         uint   `json:"id"`
	FileName   string `json:"file_name"`
	StoredName string `json:"stored_name"`
	FilePath   string `json:"file_path"`
	FileSize   int64  `json:"file_size"`
	FileSizeStr string `json:"file_size_str"`
	FileType   string `json:"file_type"`
	FileIcon   string `json:"file_icon"`
	UploadTime string `json:"upload_time"`
}

func ListFiles(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var files []models.File
		
		if err := db.Order("upload_time DESC").Find(&files).Error; err != nil {
			c.JSON(http.StatusInternalServerError, ListResponse{
				Code:    500,
				Message: "查询文件列表失败: " + err.Error(),
			})
			return
		}

		var fileList []FileListItem
		for _, f := range files {
			fileList = append(fileList, FileListItem{
				ID:          f.ID,
				FileName:    f.FileName,
				StoredName:  f.StoredName,
				FilePath:    f.FilePath,
				FileSize:    f.FileSize,
				FileSizeStr: formatFileSize(f.FileSize),
				FileType:    f.FileType,
				FileIcon:    getFileIcon(f.FileType),
				UploadTime:  f.UploadTime.Format("2006-01-02 15:04:05"),
			})
		}

		if fileList == nil {
			fileList = []FileListItem{}
		}

		c.JSON(http.StatusOK, ListResponse{
			Code:    200,
			Message: "获取文件列表成功",
			Data:    fileList,
		})
	}
}
