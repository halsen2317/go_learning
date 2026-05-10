package handlers

import (
	"file-share/models"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DeleteRequest struct {
	ID uint `json:"id" binding:"required"`
}

type DeleteResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func DeleteFile(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req DeleteRequest
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, DeleteResponse{
				Code:    400,
				Message: "请求参数错误: " + err.Error(),
			})
			return
		}

		var file models.File
		if err := db.First(&file, req.ID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, DeleteResponse{
					Code:    404,
					Message: "文件记录不存在",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, DeleteResponse{
				Code:    500,
				Message: "查询文件记录失败: " + err.Error(),
			})
			return
		}

		if _, err := os.Stat(file.FilePath); err == nil {
			if err := os.Remove(file.FilePath); err != nil {
				c.JSON(http.StatusInternalServerError, DeleteResponse{
					Code:    500,
					Message: "删除物理文件失败: " + err.Error(),
				})
				return
			}
		}

		if err := db.Delete(&file).Error; err != nil {
			c.JSON(http.StatusInternalServerError, DeleteResponse{
				Code:    500,
				Message: "删除文件记录失败: " + err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, DeleteResponse{
			Code:    200,
			Message: "文件删除成功",
		})
	}
}
