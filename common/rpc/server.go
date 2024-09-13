package rpc

import (
	"dreamEbagCommand/global"
	accountPro "dreamEbagCommand/proto/account"
	"dreamEbagCommand/utils"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
)

type GrpcConfig struct {
	Addr         string
	RegisterFunc func(*grpc.Server)
}

func InitGrpcServer() *grpc.Server {
	c := &GrpcConfig{
		Addr: global.ServerConfig.Grpc.LocalAddr,
		RegisterFunc: func(server *grpc.Server) {
			// 注册服务
			accountPro.RegisterUserServiceServer(server, &accountPro.AccountRpcService{})
			//accountPro.RegisterUserServiceServer(server, &accountPro.AccountRpcService{})
		},
	}
	s := grpc.NewServer(
		grpc.UnaryInterceptor(utils.UnaryServerInterceptor()),
	)
	c.RegisterFunc(s)
	fmt.Println(fmt.Sprintf("RPC服务启动:%s", global.ServerConfig.Grpc.LocalAddr))
	lis, err := net.Listen("tcp", global.ServerConfig.Grpc.LocalAddr)
	if err != nil {
		log.Fatalln("RPC服务启动失败: ", err)
	}
	go func() {
		if err = s.Serve(lis); err != nil {
			log.Fatalln("Fatal error serve: ", err)
		}
	}()
	return s
}
