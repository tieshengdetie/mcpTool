package rpc

import (
	"dreamEbagCommand/global"
	accountPro "dreamEbagCommand/proto/account"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// UserServiceRpcClient 用户服务客户端
var UserServiceRpcClient accountPro.UserServiceClient

func InitRpcClient() {
	InitUserServiceGrpcClient()
}

func InitUserServiceGrpcClient() {
	//conn, err := grpc.Dial("127.0.0.1:8881", grpc.WithTransportCredentials(insecure.NewCredentials()))
	target := global.ServerConfig.Grpc.RemoteAddr
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	UserServiceRpcClient = accountPro.NewUserServiceClient(conn)
}
