package user_store_elasticsearch

import (
	"bitbucket.org/epicglue/common/model"
	"bitbucket.org/epicglue/connection/index/elasticsearch"
)

func (inx UserStoreElasticsearch) CreateIndexForUser(user *model.User) error {
	es := elasticsearch.NewElasticsearch()
	return es.CreateIndex(user.IndexName())
}
