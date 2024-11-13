package config

// DataSourceConfig 数据库的结构体
type DataSourceConfig struct {
	DriverName string `mapstructure:"driverName"`
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	Database   string `mapstructure:"database"`
	Username   string `mapstructure:"username"`
	Password   string `mapstructure:"password"`
	Charset    string `mapstructure:"charset"`
	Loc        string `mapstructure:"loc"`
}

// grpc配置
type GrpcConfig struct {
	LocalAddr  string `mapstructure:"localAddr"`
	RemoteAddr string `mapstructure:"remoteAddr"`
}

// ServerConfig 整个项目的配置
type ServerConfig struct {
	Port              int                     `mapstructure:"port"`
	Salt              string                  `mapstructure:"salt"`
	DataSource        DataSourceConfig        `mapstructure:"datasource"`
	DwsDataSource     DataSourceConfig        `mapstructure:"dwsDatasource"`
	DreamDataSource   DataSourceConfig        `mapstructure:"dreamEbagDatabase"`
	MiddleDataSource  DataSourceConfig        `mapstructure:"middlePlatDatabase"`
	Grpc              GrpcConfig              `mapstructure:"grpc"`
	Mongo             map[string]MongoConfig  `mapstructure:"mongo"`
	DataWarehouse     DataWarehouseConfig     `mapstructure:"dataWarehouse"`
	MiddleWare        MiddleWareConfig        `mapstructure:"middleWare"`
	MiddleWareTest    MiddleWareConfig        `mapstructure:"middleWare-test"`
	HomeworkService   HomeworkServiceConfig   `mapstructure:"homeworkService"`
	QuestionBank      QuestionBankConfig      `mapstructure:"questionBank"`
	DreamQuestionBank DreamQuestionBankConfig `mapstructure:"dreamQuestionBank"`
	VerifyToken       VerifyTokenConfig       `mapstructure:"verifyToken"`
	CourseUrl         string                  `mapstructure:"courseUrl"`
	TopicUrl          string                  `mapstructure:"topicUrl"`
	WrongQuestionUrl  string                  `mapstructure:"wrongQuestionUrl"`
	Kafka             KafkaConfig             `mapstructure:"kafka"`
	AccountGenerator  AccountGenerator        `mapstructure:"accountGenerator"`
	Redis             RedisConfig             `mapstructure:"redis"`
	AliYunModel       AliYunModelConfig       `mapstructure:"aliYunModel"`
}
type KafkaConfig struct {
	Brokers  string `mapstructure:"brokers"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
}
type MongoConfig struct {
	URI string
}

// DataWarehouseConfig 数仓配置
type DataWarehouseConfig struct {
	BaseUrl   string `mapstructure:"baseUrl"`
	AppKey    string `mapstructure:"appKey"`
	AppSecret string `mapstructure:"appSecret"`
}

// MiddleWareConfig 中台配置
type MiddleWareConfig struct {
	BaseUrl string `mapstructure:"baseUrl"`
}

// 作业系统的接口
type HomeworkServiceConfig struct {
	BaseUrl string `mapstructure:"baseUrl"`
}

// QuestionBankConfig 中山题库的接口
type QuestionBankConfig struct {
	BaseUrl string `mapstructure:"baseUrl"`
}

// DreamQuestionBankConfig 中山题库的接口
type DreamQuestionBankConfig struct {
	BaseUrl   string `mapstructure:"baseUrl"`
	AppId     string `mapstructure:"appId"`
	AppSecret string `mapstructure:"appSecret"`
}

type VerifyTokenConfig struct {
	BaseUrl string `mapstructure:"baseUrl"`
}

type AccountGenerator struct {
	BaseUrl  string `mapstructure:"baseUrl"`
	ApiToken string `mapstructure:"apiToken"`
}
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Password string `mapstructure:"password"`
}

type AliYunModelConfig struct {
	BaseUrl string `mapstructure:"baseUrl"`
	AppKey  string `mapstructure:"appKey"`
}
