package main

import (
	"dreamEbagCommand/global"
	"dreamEbagCommand/initialize"
	"dreamEbagCommand/utils"
	"fmt"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

// Case2CamelDws  下划线转驼峰(大驼峰)
func Case2CamelDws(name string) string {
	name = strings.Replace(name, "_", " ", -1) // 根据_来替换成空格
	name = strings.Title(name)                 // 全部大写
	return strings.Replace(name, " ", "", -1)  // 删除空格
}

// LowerCamelCaseDws 转换为小驼峰
func LowerCamelCaseDws(name string) string {
	name = Case2CamelDws(name)
	return strings.ToLower(name[:1]) + name[1:]
}

func generateCode(db *gorm.DB, outPath, modelPkgPath string) {
	// 构造生成器实例
	g := gen.NewGenerator(gen.Config{
		OutPath:           outPath,      // curd代码的输出路径
		ModelPkgPath:      modelPkgPath, // model代码的输出路径
		Mode:              gen.WithDefaultQuery | gen.WithoutContext | gen.WithQueryInterface,
		FieldNullable:     false, // generate pointer when field is nullable
		FieldCoverable:    false, // generate pointer when field has default value
		FieldSignable:     false, // detect integer field's unsigned type, adjust generated data type
		FieldWithIndexTag: false, // generate with gorm index tag
		FieldWithTypeTag:  true,  // generate with gorm column type tag
	})

	// 设置目标 db
	g.UseDB(db)

	// 自定义字段的数据类型
	dataMap := map[string]func(detailType gorm.ColumnType) (dataType string){
		"tinyint":   func(detailType gorm.ColumnType) (dataType string) { return "int64" },
		"smallint":  func(detailType gorm.ColumnType) (dataType string) { return "int64" },
		"mediumint": func(detailType gorm.ColumnType) (dataType string) { return "int64" },
		"bigint": func(detailType gorm.ColumnType) (dataType string) {
			if detailType.Name() == "version" {
				return "Version"
			}
			return "int64"
		},
		"int": func(detailType gorm.ColumnType) (dataType string) {
			if detailType.Name() == "version" {
				return "Version"
			}
			return "int64"
		},
		"json":      func(detailType gorm.ColumnType) (dataType string) { return "JSON" },      // 自定义json数据类型
		"timestamp": func(detailType gorm.ColumnType) (dataType string) { return "LocalTime" }, // 自定义时间
		"datetime":  func(detailType gorm.ColumnType) (dataType string) { return "LocalTime" }, // 自定义时间
		"decimal":   func(detailType gorm.ColumnType) (dataType string) { return "Decimal" },   // 金额类型全部转换为第三方库,github.com/shopspring/decimal
	}
	// 要先于`ApplyBasic`执行
	g.WithDataTypeMap(dataMap)

	// 给生成的结构体扩展自己要的名字
	g.WithModelNameStrategy(func(tableName string) (modelName string) {
		return Case2CamelDws(strings.ToUpper(tableName[:1]) + tableName[1:] + "Entity")
	})

	// 自定义模型结体字段的标签
	jsonField := gen.FieldJSONTagWithNS(func(columnName string) (tagContent string) {
		toStringField := `id, `
		if strings.Contains(toStringField, columnName) {
			return columnName + ",string"
		} else if strings.Contains(`deleted_at`, columnName) {
			return "-"
		}
		return columnName
	})
	autoUpdateTimeField := gen.FieldGORMTag("updated_at", func(tag field.GormTag) field.GormTag {
		return map[string][]string{
			"column":  {"updated_at"},
			"comment": {"更新时间"},
		}
	})
	autoCreateTimeField := gen.FieldGORMTag("created_at", func(tag field.GormTag) field.GormTag {
		return map[string][]string{
			"column":  {"created_at"},
			"comment": {"创建时间"},
		}
	})
	softDeleteField := gen.FieldType("deleted_at", "gorm.DeletedAt")

	// 模型自定义选项组
	fieldOpts := []gen.ModelOpt{jsonField, autoCreateTimeField, autoUpdateTimeField, softDeleteField}

	// 创建所有表的模型文件
	allModel := g.GenerateAllTable(fieldOpts...)

	// 应用模型选项组
	g.ApplyBasic(allModel...)

	// 执行生成操作
	g.Execute()
}

func main() {
	initialize.InitConfig("dev")
	fmt.Println(utils.MapToJson(global.ServerConfig), "配置文件")

	// 数据库1配置
	username1 := global.ServerConfig.DataSource.Username
	password1 := global.ServerConfig.DataSource.Password
	hostname1 := global.ServerConfig.DataSource.Host
	port1 := global.ServerConfig.DataSource.Port
	database1 := global.ServerConfig.DataSource.Database
	dsn1 := fmt.Sprintf("%s:%s@(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username1, password1, hostname1, port1, database1)

	// 连接数据库1
	db1, err1 := gorm.Open(mysql.Open(dsn1))
	if err1 != nil {
		panic(fmt.Errorf("cannot establish db connection: %w", err1))
	}
	// 为数据库1生成代码
	generateCode(db1, "./dao/sync_dao", "./model/sync_model")
	// 数据库2配置
	//username2 := global.ServerConfig.DwsDataSource.Username
	//password2 := global.ServerConfig.DwsDataSource.Password
	//hostname2 := global.ServerConfig.DwsDataSource.Host
	//port2 := global.ServerConfig.DwsDataSource.Port
	//database2 := global.ServerConfig.DwsDataSource.Database
	//dsn2 := fmt.Sprintf("%s:%s@(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
	//	username2, password2, hostname2, port2, database2)
	//
	//// 连接数据库2
	//db2, err2 := gorm.Open(mysql.Open(dsn2))
	//if err2 != nil {
	//	panic(fmt.Errorf("cannot establish db connection: %w", err2))
	//}
	//
	//// 为数据库2生成代码
	//generateCode(db2, "./dao/dws_dao", "./model/dws_model")
}
