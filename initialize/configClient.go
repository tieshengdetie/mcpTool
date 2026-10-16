package initialize

import (
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

type NacosClient struct {
	Host         string
	Port         uint64
	ConfigClient config_client.IConfigClient
	NamingClient naming_client.INamingClient
}

func NewNacosClient(host string, port uint64, configClient config_client.IConfigClient, namingClient naming_client.INamingClient) *NacosClient {

	return &NacosClient{
		Host:         host,
		Port:         port,
		ConfigClient: configClient,
		NamingClient: namingClient,
	}
}
func InitConfigClient() (*NacosClient, error) {
	var host = "172.16.1.205"
	var port uint64 = 8848
	// Nacos服务器地址
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: host,
			Port:   port,
		},
	}
	// 客户端配置
	clientConfig := constant.ClientConfig{
		NamespaceId:         "public", // 如果不需要命名空间，可以留空
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogDir:              "/tmp/nacos/log",
		CacheDir:            "/tmp/nacos/cache",
		LogLevel:            "debug",
		Username:            "nacos",
		Password:            "123",
	}

	// 创建配置客户端
	configClient, err := clients.CreateConfigClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
	// 创建服务发现客户端的另一种方式 (推荐)
	namingClient, err := clients.NewNamingClient(
		vo.NacosClientParam{
			ClientConfig:  &clientConfig,
			ServerConfigs: serverConfigs,
		},
	)
	if err != nil {
		return nil, err
	}

	return NewNacosClient(host, port, configClient, namingClient), nil
}
