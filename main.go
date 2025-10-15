package main

import (
	_ "DreamSyncTool/common"
	"DreamSyncTool/global"
	"DreamSyncTool/initialize"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var envString string

func init() {
	flag.StringVar(&envString, "envString", "dev", "请输入当前环境配置文件")
}

func main() {
	flag.Parse()
	fmt.Println(envString, "当前环境")
	// 1.初始化配置
	initialize.InitConfig2(envString)
	//initialize.InitConfig(envString)
	//initialize.InitDreamDB()
	//initialize.InitMiddleDB()
	initialize.InitDreamQwenDB()
	initialize.InitDB()
	//initialize.InitDwsDB()
	//initialize.InitMongo()
	//initialize.InitRedisDb()
	// 初始化PostgreSQL数据库
	initialize.InitPgTcmsDB()
	//初始化自定义校验器
	//initialize.InitValidate()
	//2.初始化路由
	router := initialize.Routers()

	//consumer := kafka.StartConsumer()
	//注册rpc服务端
	//gc := rpc2.InitGrpcServer()
	//注册rpc客户端
	//rpc2.InitRpcClient()
	//获取端口号
	PORT := strconv.Itoa(global.ServerConfig.Port)
	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", PORT),
		Handler: router,
	}
	// 启动服务
	fmt.Println(fmt.Sprintf("HTTP服务启动:localhost:%s", PORT))
	// 优雅退出程序
	go func() {
		// 启动服务
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println(fmt.Sprintf("HTTP服务启动失败:%s", err.Error()))
		}
	}()
	exit := make(chan os.Signal)
	signal.Notify(exit, syscall.SIGINT, syscall.SIGTERM)
	<-exit
	// 优雅关闭 HTTP 服务
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	//consumer.Close()
	//gc.Stop()
}
