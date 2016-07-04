package user_store_elasticsearch

import (
	"github.com/yezooz/api/connection/index"
	"github.com/yezooz/api/connection/index/elasticsearch"
	"github.com/yezooz/common/helpers"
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
