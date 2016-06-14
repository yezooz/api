package item_store_elasticsearch

import (
	"bitbucket.org/epicglue/common/model"
	"bitbucket.org/epicglue/item/data_source"
)

func (es ItemStoreElasticsearch) Count(user *model.User, ds *data_source.DataSource) int64 {
	return es.connection.Count(user.IndexName(), ds.BuildSearchQuery(), es.countLimit)
}
