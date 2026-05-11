package routes

import (
	"docker-gin/config"
	"docker-gin/controller"
	"docker-gin/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(cfg *config.Config, authCtr *controller.AuthController, wordCtr *controller.WordController) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/register", authCtr.Register)
		api.POST("/login", authCtr.Login)

		auth := api.Group("")
		auth.Use(middleware.Auth(cfg))
		{
			word := auth.Group("/word")
			{
				word.POST("/query", wordCtr.QueryWord)
				word.POST("/save", wordCtr.SaveWord)
				word.GET("/list", wordCtr.ListWords)
				word.DELETE("/:id", wordCtr.DeleteWord)
			}
		}
	}

	return r
}
