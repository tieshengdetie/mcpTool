package base

import (
	"go.mongodb.org/mongo-driver/bson"
	"net/http"
)

// BsonA from bson.A
type BsonA = bson.A

// BsonE from bson.E
type BsonE = bson.E

// BsonD from bson.D
type BsonD = bson.D

// BsonM from bson.M
type BsonM = bson.M

const (
	MONGO_DELETE_TYPE_SOFT = int64(1)
	MONGO_DELETE_TYPE_HARD = int64(2)
)

// PageData 返回页面数据
type PageData struct {
	List     []BsonM `json:"list"`
	Total    int64   `json:"total"`
	Page     int     `json:"page"`
	PageSize int     `json:"pageSize"`
}

// MongoContext mongoV2上下文结构
type MongoContext struct {
	Request *http.Request
	IP      string
	Extent  MongoContextExtent
	Level   int64
}

// MongoContextExtent mongoV2相对于request扩展
type MongoContextExtent struct {
	LogDescription string
	CacheStatus    bool
	Params         BsonM // 接处理参数，供函数重载使用
}
