package user_store_elasticsearch

import (
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/connection/index/elasticsearch"
)

func (inx UserStoreElasticsearch) CreateIndexForUser(user *model.User) error {
	es := elasticsearch.NewElasticsearch()
	return es.CreateIndex(user.IndexName())
}
