package core

import (
	"github.com/2329497804/blogX-server/global"
	river "github.com/2329497804/blogX-server/service/river_service"
	"github.com/sirupsen/logrus"
)

func InitMysqlES() {
	rc := global.Config.River
	if !rc.Enable {
		logrus.Infof("关闭mysql同步")
		return
	}
	e := global.Config.ES
	if e.Addr == "" {
		logrus.Infof("未配置es, 关闭mysql同步")
		return
	}
	r, err := river.NewRiver()
	if err != nil {
		logrus.Fatalf("init river err: %s", err)
	}

	go r.Run()
	logrus.Infof("init river success")
}
