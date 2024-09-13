package kafka

import (
	"context"
	"dreamEbagCommand/global"
	"github.com/segmentio/kafka-go"
	"strings"
)

// MessageHandler 消息处理器接口
type MessageHandler interface {
	HandleMessage(message kafka.Message)
}
type HandlerMap map[string]MessageHandler

var GroupIdMap = map[string]string{}

var TopicHandlerMapping = make(HandlerMap)

func RegisterHandler(topic string, handler MessageHandler, groupId string) {
	TopicHandlerMapping[topic] = handler
	GroupIdMap[topic] = groupId
}
func StartConsumer() *Consumer {
	config := global.ServerConfig.Kafka
	brokers := strings.Split(config.Brokers, ",")
	// 创建 Kafka 消费者：根据 handlers 的 key 和对应的 groupID 创建消费者
	consumer := NewConsumer(brokers, TopicHandlerMapping, GroupIdMap, "", "")
	// 启动 Kafka 消费服务
	go func() {
		ctx := context.Background()
		consumer.StartConsumingWithHandlers(ctx, TopicHandlerMapping)
	}()

	return consumer
}
func StartConsumerWithSasl() *Consumer {
	config := global.ServerConfig.Kafka
	brokers := strings.Split(",", config.Brokers)
	userName := config.User
	password := config.Password
	// 创建 Kafka 消费者：根据 handlers 的 key 和对应的 groupID 创建消费者
	consumer := NewConsumerWithSasl(brokers, TopicHandlerMapping, GroupIdMap, userName, password)
	// 启动 Kafka 消费服务
	go func() {
		ctx := context.Background()
		consumer.StartConsumingWithHandlers(ctx, TopicHandlerMapping)
	}()

	return consumer
}
