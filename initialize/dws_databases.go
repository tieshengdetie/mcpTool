package initialize

import (
	"dreamEbagCommand/dao/dws_dao"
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
	dwsDbOnce sync.Once
)

func InitDwsDB() {
	dwsDbOnce.Do(func() {
		// 从配置文件中获取参数
		host := global.ServerConfig.DwsDataSource.Host
		port := strconv.Itoa(global.ServerConfig.DwsDataSource.Port)
		database := global.ServerConfig.DwsDataSource.Database
		username := global.ServerConfig.DwsDataSource.Username
		password := global.ServerConfig.DwsDataSource.Password
		charset := global.ServerConfig.DwsDataSource.Charset
		loc := global.ServerConfig.DwsDataSource.Loc
		fmt.Println(host, port, database, username, password, "===bbb===>")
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
		dws_dao.SetDefault(db)
		global.DwsDB = db
	})
}
