package global

import (
	"DreamSyncTool/config"

	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	// ServerConfig 配置项
	ServerConfig *config.ServerConfig = &config.ServerConfig{}
	// Logger 日志
	Logger *zap.Logger
	// DB 数据库
	DB       *gorm.DB
	DwsDB    *gorm.DB
	DreamDB  *gorm.DB
	MiddleDB *gorm.DB
	QwenDB   *gorm.DB
	PostDB   *gorm.DB
	RedisDb  *redis.Client
	Mongo    map[string]*mongo.Client
)
