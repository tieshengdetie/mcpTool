package initialize

import (
	"DreamSyncTool/global"
	"fmt"
	"strconv"
	"sync"

	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var (
	postDbOnce sync.Once
)

// InitPgTcmsDB 初始化PostgreSQL数据库
func InitPgTcmsDB() {
	postDbOnce.Do(func() {
		// 从配置文件中获取参数
		host := global.ServerConfig.PgsqlTcmsDB.Host
		port := strconv.Itoa(global.ServerConfig.PgsqlTcmsDB.Port)
		database := global.ServerConfig.PgsqlTcmsDB.Database
		username := global.ServerConfig.PgsqlTcmsDB.Username
		password := global.ServerConfig.PgsqlTcmsDB.Password

		// PostgreSQL连接字符串
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
			host,
			username,
			password,
			database,
			port,
		)

		fmt.Println("PostgreSQL数据库连接:", dsn)

		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:                                   logger.Default.LogMode(logger.Info),
			DisableForeignKeyConstraintWhenMigrating: true, // 自动创建表的时候不创建外键
			NamingStrategy: schema.NamingStrategy{ // 自动创建表时候表名的配置
				SingularTable: true,
			},
		})
		if err != nil {
			fmt.Println("打开PostgreSQL数据库失败", err)
			panic("打开PostgreSQL数据库失败" + err.Error())
		}

		// 设置全局变量
		global.PostDB = db
	})
}
