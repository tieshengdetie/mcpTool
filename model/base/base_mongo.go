package base

import (
	"context"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"encoding/json"
	"errors"
	"log"
	"reflect"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/mongo" //MongoDB的Go驱动包
	"go.mongodb.org/mongo-driver/mongo/options"
)

// BaseMongo mongo基类
type BaseMongo struct {
	Client            *mongo.Client //非单例，禁用
	Conn              string
	DbName            string
	ColName           string
	Db                *mongo.Database
	Col               *mongo.Collection
	Error             error
	PK                string        // 系统需要，默认PK = id, 如果不需要自定义主键, 请默认设置PK为_id.
	ManualCreate      bool          // 是否只支持手动创建
	DeleteType        int64         // 默认 1：软删除
	CacheStatus       bool          //默认false
	CacheDurationTime time.Duration //默认false
	//PkInc   int
	GetNextID func() int64   // 重写id获取规则
	GetMaxID  func() int64   // 重写id获取规则
	GetConfig func() []BsonM // 重写配置获取规则
}

type MongoCol interface {
	QueryOne(query BsonM, params BsonM) BsonM
	QueryList(query BsonM, params BsonM) []BsonM
	Count(query BsonM, params BsonM) int64
	QueryDict(query BsonM, key string, value string, params BsonM) BsonM
}

// initialize 初始化函数
func (mongo *BaseMongo) Initialize() {
	// mongo.Session = global.GVA_MONGO.Clone()
	if _, ok := global.Mongo[mongo.Conn]; ok {
		mongo.Client = global.Mongo[mongo.Conn]
	} else {
		mongo.Client = global.Mongo["default"]
	}
	if mongo.PK == "" {
		// 默认主键为id
		mongo.PK = "id"
	}
	if mongo.ManualCreate == false && mongo.GetNextID == nil {
		//panic("GetNextID函数未定义")
		mongo.GetNextID = mongo.GetNextIDDefault
		mongo.GetMaxID = mongo.GetMaxIDDefault
		// mongo.Error = err
	}
	if mongo.GetMaxID == nil {
		mongo.GetMaxID = mongo.GetMaxIDDefault
		// mongo.Error = err
	}
	if mongo.DeleteType == int64(0) {
		mongo.DeleteType = MONGO_DELETE_TYPE_SOFT
	}
	if mongo.CacheDurationTime == time.Duration(0) {
		mongo.CacheDurationTime = 1000 * 1000 * 1000 * 86400
	}
	mongo.SetDatabase()
	mongo.SetCollection()
}

//Close 关闭mongo链接函数
// func (mongo *BaseMongo) Close() {
// 	_ = mongo.Client.Disconnect(context.TODO())
// }

// SetDatabase 设置数据库
func (mongo *BaseMongo) SetDatabase() (result bool) {
	if mongo.DbName != "" {
		mongo.Db = mongo.Client.Database(mongo.DbName)
		result = true
	} else {
		mongo.Error = errors.New("数据库名称未定义")
		result = false
	}
	return
}

// SetCollection 设置数据库集合
func (mongo *BaseMongo) SetCollection() (result bool) {
	if mongo.DbName != "" && mongo.ColName != "" {
		mongo.Col = mongo.Client.Database(mongo.DbName).Collection(mongo.ColName)
		result = true
	} else {
		mongo.Error = errors.New("数据库或表名称未定义")
		result = false
	}
	return
}

//SetPkInc 设置自增值
//func (mongo *BaseMongo) SetPkInc(inc int) {
//	mongo.PkInc = inc
//}

// QueryOne 查询单条记录
func (mongo *BaseMongo) QueryOne(filter BsonM, params BsonM) (result BsonM) {
	if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
		filter["deleteTime"] = BsonM{"$exists": false}
	}
	opt := &options.FindOneOptions{}
	if _, ok := params["projection"]; ok {
		opt.SetProjection(params["projection"].(BsonM))
	}
	if _, ok := params["sort"]; ok {
		opt.SetSort(params["sort"].(BsonM))
	}
	mongo.Error = mongo.Col.FindOne(context.Background(), filter, opt).Decode(&result)
	return
}

// QueryList 批量查询文档
// filter 过滤条件
// params 参数
func (mongo *BaseMongo) QueryList(filter BsonM, params BsonM) (result []BsonM) {
	redisKey := "mongo" + "_" + mongo.DbName + "_" + mongo.ColName + "_" + "QueryList"
	filterLen := len(filter) // 获取过滤条件的长度
	ctx := context.Background()
	// 如果开启了缓存并且过滤条件为空，则尝试从缓存中获取结果
	if mongo.CacheStatus && filterLen == 0 {

		resultStr := global.RedisDb.Get(ctx, redisKey).Val()
		err := json.Unmarshal([]byte(resultStr), &result)
		if err == nil {
			return // 如果成功解析缓存结果，则直接返回
		}
	}

	// 如果删除类型为软删除，则添加过滤条件以排除已删除的数据
	if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
		filter["deleteTime"] = BsonM{"$exists": false}
	}

	opt := options.Find() // 创建查询选项

	// 设置投影（指定要返回的字段）
	if _, ok := params["projection"]; ok {
		opt.SetProjection(params["projection"].(BsonM))
	}

	// 设置排序规则
	if _, ok := params["sort"]; ok {
		if reflect.TypeOf(params["sort"]).Kind() == reflect.String {
			opt.SetSort(BsonM{params["sort"].(string): 1})
		} else {
			opt.SetSort(params["sort"].(BsonM))
		}
	}

	// 设置跳过的记录数
	if _, ok := params["skip"]; ok {
		skip64, err := utils.InterfaceToInt64(params["skip"])
		if err == nil {
			opt.SetSkip(skip64)
		}
		mongo.Error = err
	}

	// 设置返回的记录数限制
	if _, ok := params["limit"]; ok {
		limit64, err := utils.InterfaceToInt64(params["limit"])
		if err == nil {
			opt.SetLimit(limit64)
		}
		mongo.Error = err
	}

	// 设置批量大小
	if _, ok := params["batch_size"]; ok {
		batchSize32, err := utils.InterfaceToInt32(params["batch_size"])
		if err == nil {
			opt.SetBatchSize(batchSize32)
		}
		mongo.Error = err
	}

	// 执行查询操作
	cursor, err := mongo.Col.Find(context.Background(), filter, opt)
	if err != nil {
		log.Fatal(err)
	}

	// 遍历查询结果
	for cursor.Next(context.Background()) {
		resultItem := make(BsonM)
		err := cursor.Decode(&resultItem) // 解码当前记录为BsonM类型
		if err != nil {
			mongo.Error = err
		}
		result = append(result, resultItem) // 将解码后的记录添加到结果集中
	}

	err = cursor.Close(context.Background()) // 关闭游标
	if err != nil {
		mongo.Error = err
	}

	// 如果开启了缓存、过滤条件为空且结果集行数小于10000，则将结果存储到缓存中
	if mongo.CacheStatus && filterLen == 0 && len(result) < 10000 {
		resultStr, err := json.Marshal(result)
		if err == nil {
			global.RedisDb.Set(ctx, redisKey, resultStr, mongo.CacheDurationTime)
		}
	}

	return result
}

// QueryPage 分页查询文档
func (mongo *BaseMongo) QueryPage(filter BsonM, page int, pageSize int, params BsonM) (result PageData) {
	if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
		filter["deleteTime"] = BsonM{"$exists": false}
	}
	if page <= 1 {
		page = 1
	}
	skip := (page - 1) * pageSize
	limit := pageSize
	params["skip"] = skip
	params["limit"] = limit
	result.Total = mongo.Count(filter, BsonM{})
	result.Page = page
	result.PageSize = pageSize
	result.List = mongo.QueryList(filter, params)
	return
}

// QueryDict 查询键值对
func (mongo *BaseMongo) QueryDict(filter BsonM, key string, value string, params BsonM) (result BsonM) {
	redisKey := "mongo" + "_" + mongo.DbName + "_" + mongo.ColName + "_" + "QueryDict"
	filterLen := len(filter)
	ctx := context.Background()
	if mongo.CacheStatus && filterLen == 0 {
		resultStr := global.RedisDb.Get(ctx, redisKey).Val()
		err := json.Unmarshal([]byte(resultStr), &result)
		if err == nil {
			return
		}
	}
	if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
		filter["deleteTime"] = BsonM{"$exists": false}
	}
	params["field"] = BsonM{key: 1, value: 1}
	list := mongo.QueryList(filter, params)
	dict := make(BsonM)
	for _, item := range list {
		// todo : 设置key,name转换类型,解决json排序问题
		targetKey, err := utils.InterfaceToString(item[key])
		if err == nil {
			dict[targetKey] = item[value]
		} else {
			mongo.Error = errors.New("key类型转换异常")
		}
	}
	result = dict
	//小于10000行才进行存储
	if mongo.CacheStatus && filterLen == 0 && len(result) < 10000 {
		resultStr, err := json.Marshal(result)
		if err == nil {
			global.RedisDb.Set(ctx, redisKey, resultStr, mongo.CacheDurationTime)
		}
	}
	return
}

// QueryDictToOption 查询键值对并转Option
func (mongo *BaseMongo) QueryDictToOption(filter BsonM, key string, value string, params BsonM) (result []BsonM) {
	if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
		filter["deleteTime"] = BsonM{"$exists": false}
	}
	params["field"] = BsonM{key: 1, value: 1}
	list := mongo.QueryList(filter, params)
	var option []BsonM
	for _, item := range list {
		option = append(option, BsonM{"label": item[value], "value": item[key]})
	}
	result = option
	return
}

// Count 根据条件获取记录数量
func (mongo *BaseMongo) Count(filter BsonM, params BsonM) (result int64) {
	redisKey := "mongo" + "_" + mongo.DbName + "_" + mongo.ColName + "_" + "Count"
	filterLen := len(filter)
	ctx := context.Background()
	if mongo.CacheStatus && filterLen == 0 {
		resultStr := global.RedisDb.Get(ctx, redisKey).Val()
		if resultStr != "" {
			result, _ = utils.InterfaceToInt64(resultStr)
			return
		}
	}
	if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
		filter["deleteTime"] = BsonM{"$exists": false}
	}
	opt := new(options.CountOptions)
	if _, ok := params["Hint"]; ok {
		//mongo 4.0.3
		opt.SetHint(params["Hint"])
	}
	result, mongo.Error = mongo.Col.CountDocuments(context.Background(), filter, opt)
	//小于10000行才进行存储
	if mongo.CacheStatus && filterLen == 0 {
		resultStr := strconv.FormatInt(result, 10)
		global.RedisDb.Set(ctx, redisKey, resultStr, mongo.CacheDurationTime)
	}
	return
}

// Distinct 根据条件获取列数据
func (mongo *BaseMongo) Distinct(key string, filter BsonM) (result []interface{}, err error) {
	redisKey := "mongo" + "_" + mongo.DbName + "_" + mongo.ColName + "_" + "Distinct" + "_" + key
	filterLen := len(filter)
	ctx := context.Background()
	if mongo.CacheStatus && filterLen == 0 {
		resultStr := global.RedisDb.Get(ctx, redisKey).Val()
		err = json.Unmarshal([]byte(resultStr), &result)
		if err == nil {
			return
		}
	}
	if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
		filter["deleteTime"] = BsonM{"$exists": false}
	}
	result, mongo.Error = mongo.Col.Distinct(context.Background(), key, filter)
	//小于10000行才进行存储
	if mongo.CacheStatus && filterLen == 0 && len(result) < 10000 {
		resultStr, err := json.Marshal(result)
		if err == nil {
			global.RedisDb.Set(ctx, redisKey, resultStr, mongo.CacheDurationTime)
		}
	}
	return
}

// Aggregate pipe别名 aggregate操作(待测试)
func (mongo *BaseMongo) Aggregate(pipeline []BsonM) (result []BsonM) {
	cursor, err := mongo.Col.Aggregate(context.Background(), pipeline)
	if err == nil {
		for cursor.Next(context.Background()) {
			// To decode into a struct, use cursor.Decode()
			resultItem := make(BsonM)
			err := cursor.Decode(&resultItem)
			if err != nil {
				mongo.Error = err
			}
			// do something with result...
			// To get the raw bson bytes use cursor.Current
			//raw := cursor.Current
			// do something with raw...
			result = append(result, resultItem)
		}
	} else {
		mongo.Error = err
	}
	return
}

// Save 保存数据
func (mongo *BaseMongo) Save(data BsonM, filter BsonM) (result interface{}) {
	if len(data) <= 0 {
		result = false
		mongo.Error = errors.New("存储数据不能为空")
	}
	if len(filter) == 0 {
		//err = mapstructure.Decode(data, mongo)
		//新增操作
		// data["_id"] = bson.NewObjectId()
		if _, ok := data[mongo.PK]; !ok {
			if mongo.ManualCreate {
				panic("请先创建主键再进行保存！")
				// mongo.Error = err
			}
			if mongo.PK != "_id" {
				data[mongo.PK] = mongo.GetNextID()
			}
		}
		//默认写入新增时间
		data["createTime"] = time.Now().Unix()
		data["updateTime"] = time.Now().Unix()
		// 可以添加 nInserted 分析
		insertResult, err := mongo.Col.InsertOne(context.Background(), data)
		if err != nil {
			result = ""
			mongo.Error = err
		} else {
			if mongo.PK == "_id" {
				result = insertResult.InsertedID
			} else {
				result = data[mongo.PK]
			}
		}
	} else {
		if mongo.DeleteType == MONGO_DELETE_TYPE_SOFT {
			filter["deleteTime"] = BsonM{"$exists": false}
		}
		//默认写入编辑时间
		data["updateTime"] = time.Now().Unix()
		//todo:解析unset、pull、push、addToSet
		data = mongo.ParseUpdateData(data)
		//更新操作
		updateResult, err := mongo.Col.UpdateMany(context.Background(), filter, data)
		if err == nil {
			result = updateResult.ModifiedCount
		} else {
			result = 0
			mongo.Error = err
		}
	}
	if mongo.CacheStatus && mongo.Error == nil {
		mongo.ClearCache()
	}
	return
}

func (mongo *BaseMongo) Delete(filter BsonM) (result int64) {
	switch mongo.DeleteType {
	case MONGO_DELETE_TYPE_SOFT:
		//软删除
		return mongo.SoftDelete(filter)
	case MONGO_DELETE_TYPE_HARD:
		//硬删除
		return mongo.HardDelete(filter)
	default:
		//默认软删除
		return mongo.SoftDelete(filter)
	}
}

func (mongo *BaseMongo) ClearCache() bool {
	redisKeyPattren := "mongo" + "_" + mongo.DbName + "_" + mongo.ColName + "*"
	ctx := context.Background()
	global.RedisDb.Keys(ctx, redisKeyPattren)
	keys, err := global.RedisDb.Keys(ctx, redisKeyPattren).Result()
	for _, k := range keys {
		global.RedisDb.Del(ctx, k)
	}
	if err != nil {
		return true
	} else {
		return false
	}
}

// HardDelete 硬删除
func (mongo *BaseMongo) HardDelete(filter BsonM) (result int64) {
	// err = mongo.Col.Remove(filter)
	info, err := mongo.Col.DeleteMany(context.Background(), filter)
	if err == nil {
		if mongo.CacheStatus {
			mongo.ClearCache()
		}
		//返回删除记录数
		result = info.DeletedCount
	} else {
		result = 0
		mongo.Error = err
	}
	return
}

// SoftDelete 软删除
// filter 查询条件
// data 软删除要写入的值，比如状态
func (mongo *BaseMongo) SoftDelete(filter BsonM) (result int64) {
	data := BsonM{}
	data["updateTime"] = time.Now().Unix()
	data["deleteTime"] = time.Now().Unix()
	data = mongo.ParseUpdateData(data)
	info, err := mongo.Col.UpdateMany(context.Background(), filter, data)
	if err == nil {
		if mongo.CacheStatus {
			mongo.ClearCache()
		}
		//返回删除记录数
		result = info.ModifiedCount
	} else {
		result = 0
		mongo.Error = err
	}
	return
}

// ParseUpdateData 格式化更新数据
func (mongo *BaseMongo) ParseUpdateData(updateData BsonM) (result BsonM) {
	update := BsonM{}
	set := BsonM{}
	unset := BsonM{}
	pull := BsonM{}
	push := BsonM{}
	addToSet := BsonM{}
	for k, v := range updateData {
		switch reflect.TypeOf(v).Kind() {
		case reflect.Map:
			temp := v.(BsonM)
			if len(temp) == 1 {
				for itype, item := range v.(BsonM) {
					switch itype {
					case "$unset":
						unset[k] = item
					case "$pull":
						pull[k] = item
					case "$push":
						push[k] = item
					case "$addToSet":
						addToSet[k] = item
					default:
						set[k] = v
						break
					}
				}
			} else {
				set[k] = v
				break
			}
		default:
			set[k] = v
			break
		}
	}
	if len(set) > 0 {
		update["$set"] = set
	}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	if len(pull) > 0 {
		update["$pull"] = pull
	}
	if len(push) > 0 {
		update["$push"] = push
	}
	if len(addToSet) > 0 {
		update["$addToSet"] = addToSet
	}
	result = update
	return
}

// GetMaxID 批量查询文档
// 只支持整形ID查询
func (mongo *BaseMongo) GetMaxIDDefault() (result int64) {
	var lastInfo BsonM
	lastInfo = mongo.QueryOne(BsonM{}, BsonM{"sort": BsonM{mongo.PK: -1}})
	if _, ok := lastInfo[mongo.PK]; ok {
		var err error
		result, err = utils.InterfaceToInt64(lastInfo[mongo.PK])
		if err != nil {
			mongo.Error = errors.New("不支持非整形id查询")
		}
	} else {
		//mongo.Error = errors.New("为查询到相关记录")
	}
	return
}

// GetNextID 批量查询文档
// 只支持整形ID获取
func (mongo *BaseMongo) GetNextIDDefault() (nextID int64) {
	maxID := mongo.GetMaxIDDefault()
	if maxID != 0 {
		nextID = maxID + 1
	} else {
		//低位
		nextID = 1
	}
	return
}

// ChangeNullToUnset 转换空字段为删除字段,保存用
func (mongo *BaseMongo) ChangeNullToUnset(inputData BsonM, defaultMap BsonM) (result BsonM) {
	for k, v := range inputData {
		deleteFlag := false
		switch reflect.TypeOf(v).Kind() {
		case reflect.String:
			if v.(string) == "" {
				deleteFlag = true
			}
		case reflect.Int, reflect.Int64, reflect.Int32:
			if defaultValue, ok := defaultMap[k]; ok {
				if utils.IntId(v) == utils.IntId(defaultValue) {
					deleteFlag = true
				}
			} else {
				if utils.IntId(v) == 0 {
					deleteFlag = true
				}
			}
		case reflect.Slice, reflect.Array:
			s := reflect.ValueOf(v)
			if s.Len() <= 0 {
				deleteFlag = true
			}
		}
		if deleteFlag {
			inputData[k] = BsonM{"$unset": 1}
		}
	}
	result = inputData
	return
}

//GetConfig 批量所有配置
//func (mongo *BaseMongo) GetConfig() (result []BsonM) {
//	return
//}

// NewBaseMongo 构造函数
func NewBaseMongo(dbName string, colName string) *BaseMongo {
	mongoModel := new(BaseMongo)
	mongoModel.DbName = dbName
	mongoModel.ColName = colName
	//mongoModel.PkInc = 1
	mongoModel.Initialize()
	return mongoModel
}
