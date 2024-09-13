package router

import (
	"dreamEbagCommand/api/questionBasket"
	"dreamEbagCommand/middleware"

	"github.com/gin-gonic/gin"
)

func InitQuestionBasketRouter(Router *gin.RouterGroup) {
	registerRouter := Router.Group("questionBasket")
	registerRouter.Use(middleware.VerifyToken())
	newQuestionBasket := questionBasket.NewQuestionBasket()
	registerRouter.POST("/insertQuestionToBasket", newQuestionBasket.InsertQuestionToBasket) // 添加题目到题篮
	registerRouter.POST("/updateQuestionToBasket", newQuestionBasket.UpdateQuestionToBasket) // 更新题目到题篮
	registerRouter.GET("/getBasketQuestion", newQuestionBasket.GetBasketQuestion)            // 获取试题篮题目

}
