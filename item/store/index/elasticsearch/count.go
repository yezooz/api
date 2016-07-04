package item_store_elasticsearch

import (
	"github.com/yezooz/api/item/data_source"
	"github.com/yezooz/common/model"
)

func (es ItemStoreElasticsearch) Count(user *model.User, ds *data_source.DataSource) int64 {
	return es.connection.Count(user.IndexName(), ds.BuildSearchQuery(), es.countLimit)
}
