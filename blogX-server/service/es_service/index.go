package es_service

import (
	"context"

	"github.com/2329497804/blogX-server/global"
	"github.com/sirupsen/logrus"
)

// CreateIndexDropFirstIfExists 创建索引若存在则先删除
func CreateIndexDropFirstIfExists(index, mapping string) {
	if ExistsIndex(index) {
		DeleteIndex(index)
	}
	CreateIndex(index, mapping)
}

// CreateIndex 创建索引
func CreateIndex(index, mapping string) {
	_, err := global.ESClient.
		CreateIndex(index).
		BodyString(mapping).Do(context.Background())
	if err != nil {
		logrus.Errorf("%s 索引创建失败: %s", index, err)
		return
	}
	logrus.Infof("%s 索引创建成功", index)
	return
}

// ExistsIndex 判断索引是否存在
func ExistsIndex(index string) bool {
	exists, _ := global.ESClient.IndexExists(index).Do(context.Background())
	return exists
}

// DeleteIndex 删除索引
func DeleteIndex(index string) {
	_, err := global.ESClient.
		DeleteIndex(index).Do(context.Background())
	if err != nil {
		logrus.Errorf("%s 索引删除失败: %s", index, err)
		return
	}
	logrus.Infof("%s 索引删除成功", index)
}
