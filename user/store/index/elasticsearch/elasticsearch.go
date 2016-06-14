package user_store_elasticsearch

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/index"
	"bitbucket.org/epicglue/connection/index/elasticsearch"
)

var log = helpers.GetLogger("user")

type UserStoreElasticsearch struct {
	Connection index.Index
}

func NewUserStoreElasticsearch() *UserStoreElasticsearch {
	return &UserStoreElasticsearch{
		Connection: elasticsearch.NewElasticsearch(),
	}
}
