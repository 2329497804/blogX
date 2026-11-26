package core

import (
	"time"

	"github.com/2329497804/blogX-server/global"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

func InitDB() *gorm.DB {
	dbs := global.Config.DB
	if len(dbs) == 0 {
		logrus.Fatalf("未配置数据库")
	}

	dc := global.Config.DB[0] // 写库

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dc.DSN()), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true, // 不生成外键约束
	})
	if err != nil {
		logrus.Fatalf("init db err: %s", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		logrus.Fatalf("init db err: %s", err)
	}
	sqlDB.SetMaxIdleConns(10)           // SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxOpenConns(100)          // SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetConnMaxLifetime(time.Hour) // SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	logrus.Infof("init db success")

	if len(dbs) > 1 {
		//读写库不为空，注册读写分离配置
		readList := make([]gorm.Dialector, 0, len(dbs)-1)
		for _, v := range dbs[1:] {
			readList = append(readList, mysql.Open(v.DSN()))
		}
		err := db.Use(dbresolver.Register(dbresolver.Config{
			Sources:  []gorm.Dialector{mysql.Open(dc.DSN())}, // 写
			Replicas: readList,                               // 读
			Policy:   dbresolver.RandomPolicy{},
		}))
		if err != nil {
			logrus.Fatalf("读写配置错误: %s", err)
		}
	}
	return db
}
