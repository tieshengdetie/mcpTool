package initialize

import (
	"dreamEbagCommand/global"
	"fmt"
	"net/url"
	"strconv"
	"sync"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var (
	middleOnce sync.Once
)

func InitMiddleDB() {
	middleOnce.Do(func() {
		// 从配置文件中获取参数
		host := global.ServerConfig.MiddleDataSource.Host
		port := strconv.Itoa(global.ServerConfig.MiddleDataSource.Port)
		database := global.ServerConfig.MiddleDataSource.Database
		username := global.ServerConfig.MiddleDataSource.Username
		password := global.ServerConfig.MiddleDataSource.Password
		charset := global.ServerConfig.MiddleDataSource.Charset
		loc := global.ServerConfig.MiddleDataSource.Loc
		fmt.Println(host, port, database, username, password, "===aaa===>")
		// 字符串拼接
		sqlStr := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=true&loc=%s",
			username,
			password,
			host,
			port,
			database,
			charset,
			url.QueryEscape(loc),
		)
		fmt.Println("数据库连接:", sqlStr)

		db, err := gorm.Open(mysql.Open(sqlStr), &gorm.Config{
			Logger:                                   logger.Default.LogMode(logger.Info),
			DisableForeignKeyConstraintWhenMigrating: true, // 自动创建表的时候不创建外键
			NamingStrategy: schema.NamingStrategy{ // 自动创建表时候表名的配置
				SingularTable: true,
				// 全部的表名前面加前缀
				//TablePrefix: "mall_",
			},
		})
		if err != nil {
			fmt.Println("打开数据库失败", err)
			panic("打开数据库失败" + err.Error())
		}
		//sync_dao.SetDefault(db)
		global.MiddleDB = db
	})
}
