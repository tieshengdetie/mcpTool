package initialize

import (
	"context"
	"log"
	"time"

	"dreamEbagCommand/global"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// InitMongo 初始化数据库
func InitMongo() {
	if global.Mongo == nil {
		global.Mongo = make(map[string]*mongo.Client)
	}

	// 从配置文件中读取 MongoDB URI 映射
	mongoConfigs := global.ServerConfig.Mongo

	for name, mongoConfig := range mongoConfigs {
		clientOptions := options.Client().ApplyURI(mongoConfig.URI).
			SetMaxConnIdleTime(20 * time.Second).
			SetMaxPoolSize(20).
			SetMinPoolSize(5)

		client, err := mongo.Connect(context.TODO(), clientOptions)
		if err != nil {
			log.Fatalf("Failed to connect to MongoDB (%s): %v", name, err)
		} else {
			log.Printf("Successfully connected to MongoDB (%s)", name)
		}

		err = client.Ping(context.TODO(), nil)
		if err != nil {
			log.Fatalf("Failed to ping MongoDB (%s): %v", name, err)
		} else {
			log.Printf("Successfully pinged MongoDB (%s)", name)
		}

		global.Mongo[name] = client
		log.Printf("Connected to MongoDB (%s) and added to global map!", name)
	}
}
