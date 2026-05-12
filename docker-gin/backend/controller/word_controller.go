package controller

import (
	"net/http"
	"strconv"

	"docker-gin/service"
	"docker-gin/utils"

	"github.com/gin-gonic/gin"
)

type WordController struct {
	wordSvc *service.WordService
}

func NewWordController(wordSvc *service.WordService) *WordController {
	return &WordController{wordSvc: wordSvc}
}

type queryWordReq struct {
	Word       string `json:"word" binding:"required"`
	AIProvider string `json:"ai_provider" binding:"required"`
}

func (ctr *WordController) QueryWord(c *gin.Context) {
	var req queryWordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "单词和AI供应商不能为空")
		return
	}

	userID := c.GetUint("user_id")
	result, saved, err := ctr.wordSvc.QueryWord(userID, req.Word, req.AIProvider)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "AI查询失败: "+err.Error())
		return
	}

	utils.Success(c, gin.H{
		"word":     result.Word,
		"meaning":  result.Meaning,
		"examples": result.Examples,
		"saved":    saved,
	})
}

type saveWordReq struct {
	Word       string   `json:"word" binding:"required"`
	Meaning    string   `json:"meaning" binding:"required"`
	Examples   []string `json:"examples" binding:"required"`
	AIProvider string   `json:"ai_provider" binding:"required"`
}

func (ctr *WordController) SaveWord(c *gin.Context) {
	var req saveWordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "请求参数不完整")
		return
	}

	userID := c.GetUint("user_id")
	word, err := ctr.wordSvc.SaveWord(userID, req.Word, req.Meaning, req.Examples, req.AIProvider)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"id":          word.ID,
		"word":        word.Word,
		"meaning":     word.Meaning,
		"examples":    req.Examples,
		"ai_provider": word.AIProvider,
		"created_at":  word.CreatedAt,
	})
}

func (ctr *WordController) ListWords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	userID := c.GetUint("user_id")
	words, total, err := ctr.wordSvc.ListWords(userID, page, pageSize)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessPage(c, words, total, page, pageSize)
}

func (ctr *WordController) DeleteWord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "无效的单词ID")
		return
	}

	userID := c.GetUint("user_id")
	if err := ctr.wordSvc.DeleteWord(uint(id), userID); err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(c, nil)
}
