package middleware

import (
	"context"
	"dreamEbagCommand/common/sendHttp"
	"dreamEbagCommand/utils"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func VerifyToken() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 从请求头中获取token
		token := ctx.GetHeader("token")
		userId := ctx.GetHeader("user_id")
		userType := ctx.GetHeader("user_type")
		platform := ctx.GetHeader("platform")
		fmt.Println(token, "当前token")
		if token == "" {
			utils.Err(ctx, http.StatusUnauthorized, "必须传递token")
			ctx.Abort()
			return
		}

		_, err := sendHttp.VerifyToken(ctx, token, userId, userType, platform)
		if err != nil {
			utils.Err(ctx, http.StatusUnauthorized, err.Error())
			ctx.Abort()
			return
		}
		tokenInfo := map[string]string{
			"token":     token,
			"user_id":   userId,
			"user_type": userType,
			"platform":  platform,
		}
		ctx.Set("tokenInfo", tokenInfo)
		appCtx := context.WithValue(ctx.Request.Context(), "tokenInfo", tokenInfo)
		ctx.Request = ctx.Request.WithContext(appCtx)
		ctx.Next()
	}

}
