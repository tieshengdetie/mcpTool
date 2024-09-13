package cmd

import (
	"context"
	"dreamEbagCommand/api/questionBasket/dto"
	"dreamEbagCommand/service"
	"fmt"
	"github.com/spf13/cobra"
)

var schoolId string
var versionCmd = &cobra.Command{
	Use:   "addStudent",
	Short: "处理学生数据",
	Long:  `处理学生数据`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("处理学生开始")
		questionBasketService := service.QuestionBasketService{}
		ctx := context.Background()
		tokenInfo := map[string]string{
			"token":     "6000004ff73452116a7788733fbe04734a19e6",
			"user_id":   "3393950431566892",
			"user_type": "2",
			"platform":  "104",
		}
		appCtx := context.WithValue(ctx, "tokenInfo", tokenInfo)
		var request = dto.GetBasketQuestionReq{
			UserID:    "123",
			SubjectID: 2,
			Stage:     1,
		}
		resp, err := questionBasketService.GetBasketQuestion(appCtx, request)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(resp)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	// server子命令接收port选项参数
	versionCmd.Flags().StringVar(&schoolId, "schoolId", "", "学校ID")
}
