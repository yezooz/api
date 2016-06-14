package item_store_elasticsearch

import (
	"github.com/yezooz/api/common/config"
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/connection/index"
	"github.com/yezooz/api/connection/index/elasticsearch"
	"github.com/yezooz/api/item/data_source"
)

var log = helpers.GetLogger("item")

type ItemStoreElasticsearch struct {
	connection index.Index
	countLimit int64
}

func NewItemStoreElasticsearch() *ItemStoreElasticsearch {
	config := config.LoadConfig()

	return &ItemStoreElasticsearch{
		connection: elasticsearch.NewElasticsearch(),
		countLimit: config.API.CountLimit,
	}
}

func (i ItemStoreElasticsearch) ProcessAllItems(user *model.User, dataSource *data_source.DataSource, fn func(*model.Items)) error {
	if err := i.connection.ScanAll(user.IndexName(), dataSource.BuildSearchQuery(), fn); err != nil {
		return err
	}

	log.Debugf("Process items for query: %s", dataSource.BuildSearchQuery())

	return nil
}
