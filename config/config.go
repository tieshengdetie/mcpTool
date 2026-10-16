package config

// DataSourceConfig 数据库的结构体
type DataSourceConfig struct {
	DriverName string `mapstructure:"driverName" yaml:"driverName"`
	Host       string `mapstructure:"host" yaml:"host"`
	Port       int    `mapstructure:"port" yaml:"port"`
	Database   string `mapstructure:"database" yaml:"database"`
	Username   string `mapstructure:"username" yaml:"username"`
	Password   string `mapstructure:"password" yaml:"password"`
	Charset    string `mapstructure:"charset" yaml:"charset"`
	Loc        string `mapstructure:"loc" yaml:"loc"`
}

// grpc配置
type GrpcConfig struct {
	LocalAddr  string `mapstructure:"localAddr" yaml:"localAddr"`
	RemoteAddr string `mapstructure:"remoteAddr" yaml:"remoteAddr"`
}

// ServerConfig 整个项目的配置
type ServerConfig struct {
	Port              int                     `mapstructure:"port" yaml:"port"`
	Salt              string                  `mapstructure:"salt" yaml:"salt"`
	DataSource        DataSourceConfig        `mapstructure:"datasource" yaml:"datasource"`
	DwsDataSource     DataSourceConfig        `mapstructure:"dwsDataSource" yaml:"dwsDataSource"`
	DreamDataSource   DataSourceConfig        `mapstructure:"dreamEbagDatabase" yaml:"dreamEbagDatabase"`
	MiddleDataSource  DataSourceConfig        `mapstructure:"middlePlatDatabase" yaml:"middlePlatDatabase"`
	DreamQwenDatabase DataSourceConfig        `mapstructure:"dreamQwenDatabase" yaml:"dreamQwenDatabase"`
	PgsqlTcmsDB       DataSourceConfig        `mapstructure:"pgsqlTcmsDB" yaml:"pgsqlTcmsDB"`
	Grpc              GrpcConfig              `mapstructure:"grpc" yaml:"grpc"`
	Mongo             map[string]MongoConfig  `mapstructure:"mongo" yaml:"mongo"`
	DataWarehouse     DataWarehouseConfig     `mapstructure:"dataWarehouse" yaml:"dataWarehouse"`
	MiddleWare        MiddleWareConfig        `mapstructure:"middleWare" yaml:"middleWare"`
	MiddleWareTest    MiddleWareConfig        `mapstructure:"middleWare-test" yaml:"middleWare-test"`
	HomeworkService   HomeworkServiceConfig   `mapstructure:"homeworkService" yaml:"homeworkService"`
	QuestionBank      QuestionBankConfig      `mapstructure:"questionBank" yaml:"questionBank"`
	DreamQuestionBank DreamQuestionBankConfig `mapstructure:"dreamQuestionBank" yaml:"dreamQuestionBank"`
	VerifyToken       VerifyTokenConfig       `mapstructure:"verifyToken" yaml:"verifyToken"`
	CourseUrl         string                  `mapstructure:"courseUrl" yaml:"courseUrl"`
	TopicUrl          string                  `mapstructure:"topicUrl" yaml:"topicUrl"`
	WrongQuestionUrl  string                  `mapstructure:"wrongQuestionUrl" yaml:"wrongQuestionUrl"`
	Kafka             KafkaConfig             `mapstructure:"kafka" yaml:"kafka"`
	AccountGenerator  AccountGenerator        `mapstructure:"accountGenerator" yaml:"accountGenerator"`
	Redis             RedisConfig             `mapstructure:"redis" yaml:"redis"`
	AliYunModel       AliYunModelConfig       `mapstructure:"aliYunModel" yaml:"aliYunModel"`
	AliYunOss         AliYunOssConfig         `mapstructure:"aliYunOss" yaml:"aliYunOss"`
}
type AliYunOssConfig struct {
	Endpoint        string `mapstructure:"endpoint" yaml:"endpoint"`
	AccessKeyId     string `mapstructure:"accessKeyId" yaml:"accessKeyId"`
	AccessKeySecret string `mapstructure:"accessKeySecret" yaml:"accessKeySecret"`
	BucketName      string `mapstructure:"bucketName" yaml:"bucketName"`
}

type KafkaConfig struct {
	Brokers  string `mapstructure:"brokers" yaml:"brokers"`
	User     string `mapstructure:"user" yaml:"user"`
	Password string `mapstructure:"password" yaml:"password"`
}

type MongoConfig struct {
	URI string `mapstructure:"uri" yaml:"uri"`
}

// DataWarehouseConfig 数仓配置
type DataWarehouseConfig struct {
	BaseUrl   string `mapstructure:"baseUrl" yaml:"baseUrl"`
	AppKey    string `mapstructure:"appKey" yaml:"appKey"`
	AppSecret string `mapstructure:"appSecret" yaml:"appSecret"`
}

// MiddleWareConfig 中台配置
type MiddleWareConfig struct {
	BaseUrl string `mapstructure:"baseUrl" yaml:"baseUrl"`
}

// 作业系统的接口
type HomeworkServiceConfig struct {
	BaseUrl string `mapstructure:"baseUrl" yaml:"baseUrl"`
}

// QuestionBankConfig 中山题库的接口
type QuestionBankConfig struct {
	BaseUrl string `mapstructure:"baseUrl" yaml:"baseUrl"`
}

// DreamQuestionBankConfig 中山题库的接口
type DreamQuestionBankConfig struct {
	BaseUrl   string `mapstructure:"baseUrl" yaml:"baseUrl"`
	AppId     string `mapstructure:"appId" yaml:"appId"`
	AppSecret string `mapstructure:"appSecret" yaml:"appSecret"`
}

type VerifyTokenConfig struct {
	BaseUrl string `mapstructure:"baseUrl" yaml:"baseUrl"`
}

type AccountGenerator struct {
	BaseUrl  string `mapstructure:"baseUrl" yaml:"baseUrl"`
	ApiToken string `mapstructure:"apiToken" yaml:"apiToken"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host" yaml:"host"`
	Password string `mapstructure:"password" yaml:"password"`
}

type AliYunModelConfig struct {
	BaseUrl string `mapstructure:"baseUrl" yaml:"baseUrl"`
	AppKey  string `mapstructure:"appKey" yaml:"appKey"`
}
