package core

import (
	"github.com/2329497804/blogX-server/global"
	"github.com/olivere/elastic/v7"
	"github.com/sirupsen/logrus"
)

func ESConnect() *elastic.Client {
	ec := global.Config.ES

	url := ec.URL
	if url == "" {
		return nil
	}
	uname := ec.Username
	pwd := ec.Password
	client, err := elastic.NewClient(
		elastic.SetURL(url),
		elastic.SetSniff(false),
		elastic.SetBasicAuth(uname, pwd),
	)
	if err != nil {
		logrus.Panicf("esConnect err:%s", err)
		return nil
	}
	logrus.Infof("esConnect success")
	return client
}
