package init

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"sync"
	"time"
	"video-srv/appconfig"
	"video-srv/model"
)

func MysqlInit() {
	var err error
	var once sync.Once
	m := appconfig.AppConf.Mysql
	// 参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name 获取详情
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		m.User,
		m.Password,
		m.Host,
		m.Port,
		m.Database)
	once.Do(func() {
		appconfig.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("mysql数据库连接成功")
	err = appconfig.DB.AutoMigrate(
		&model.Spu{},
		&model.Sku{},
		&model.SpecKey{},
		&model.SpecValue{},
		&model.Association{})
	if err != nil {
		panic(err)
	}
	fmt.Println("迁移成功")

	sqlDB, err := appconfig.DB.DB()

	// SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
}
