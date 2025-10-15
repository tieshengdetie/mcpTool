package initialize

import (
	"DreamSyncTool/global"
	"fmt"
	"net"
	"os"
	"path"

	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v2"
)

func GetEnvInfo(env string) bool {
	viper.AutomaticEnv()
	return viper.GetBool(env)
}

func InitConfig(envString string) {
	//workDir, _ := os.Getwd()
	//isDev := utils.GetEnvInfo("IS_DEV")
	//fmt.Println(workDir, "目录", isDev)
	//configFileName := path.Join(workDir, "application.prod.yml")
	//if isDev {
	//	configFileName = path.Join(workDir, "application.test.yml")
	//}
	//fmt.Println(configFileName, "文件")
	//v := viper.New()
	////文件的路径如何设置
	//v.SetConfigFile(configFileName)
	//if err := v.ReadInConfig(); err != nil {
	//	panic(err)
	//}
	//err := v.Unmarshal(&global.ServerConfig)
	//if err != nil {
	//	fmt.Println("读取配置失败")
	//}
	//fmt.Println(&global.ServerConfig)
	workDir, _ := os.Getwd()
	configFileName := path.Join(workDir, fmt.Sprintf("application.%s.yml", envString))
	fmt.Println(configFileName, "文件")
	v := viper.New()
	//文件的路径如何设置
	v.SetConfigFile(configFileName)
	if err := v.ReadInConfig(); err != nil {
		panic(err)
	}
	err := v.Unmarshal(&global.ServerConfig)
	if err != nil {
		fmt.Println("读取配置失败")
	}
	fmt.Println(&global.ServerConfig)
}

func GetDefaultEnv(key, defaultVal string) string {
	val, ok := os.LookupEnv(key)
	if ok {
		return val
	}
	return defaultVal
}

func InitConfig2(envString string) {
	nacosClient, err := InitConfigClient()
	if err != nil {
		panic(err)
	}
	content, err := nacosClient.ConfigClient.GetConfig(vo.ConfigParam{
		DataId: "DreamSyncTool",
		Group:  envString,
	})
	if err != nil {
		panic(err)
	}
	//fmt.Println(content)

	err = yaml.Unmarshal([]byte(content), global.ServerConfig)
	if err != nil {
		fmt.Println("读取配置失败")
	}
	//utils.PrintStructToJson(global.ServerConfig)
	serverIp, err := GetServiceIpLocal()
	if err != nil {
		panic(err)
	}
	// 注册客户端
	_, err = nacosClient.NamingClient.RegisterInstance(vo.RegisterInstanceParam{
		Ip:          serverIp,
		Port:        uint64(global.ServerConfig.Port),
		ServiceName: "DreamSyncTool",
		Weight:      10,
		Enable:      true,
		Healthy:     true,
		Ephemeral:   true,
		Metadata:    map[string]string{"idc": "shanghai"},
		ClusterName: "cluster-a", // 默认值DEFAULT
		GroupName:   "group-a",   // 默认值DEFAULT_GROUP
	})
	if err != nil {
		panic(err)
	}
	//监听配置变化
	err = nacosClient.ConfigClient.ListenConfig(vo.ConfigParam{
		DataId: "DreamSyncTool",
		Group:  envString,
		OnChange: func(namespace, group, dataId, data string) {
			fmt.Println("配置文件变化")
			fmt.Println(data)
			err = yaml.Unmarshal([]byte(data), global.ServerConfig)
			if err != nil {
				fmt.Println("读取配置失败")
			}
			fmt.Println("重新初始化数据库配置")
			InitDreamQwenDB()
			InitDB()
			InitPgTcmsDB()
		},
	})
	//time.Sleep(3000 * time.Second)
}

func GetServiceIpLocal() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}
	for _, address := range addrs {
		// 检查ip地址判断是否回环地址
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}
	return "", fmt.Errorf("无法获取本地IP地址")
}
