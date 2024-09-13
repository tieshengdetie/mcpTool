package account

import (
	"context"
	"dreamEbagCommand/service"
	"fmt"
)

type AccountRpcService struct {
	UnimplementedUserServiceServer
}

func (AccountRpcService) Login(ctx context.Context, msg *LoginRequest) (*LoginResponse, error) {
	service := service.AccountService{}
	// 获取参数
	num := service.GetInfo()
	fmt.Println(num)
	return &LoginResponse{
		Token: "tokenData.AccessToken",
	}, nil
}

// GetUser 获取用户信息
func (AccountRpcService) GetUser(ctx context.Context, msg *UserRequest) (*UserResponse, error) {

	return &UserResponse{
		UserId:   1,
		UserName: "tie",
	}, nil
}
