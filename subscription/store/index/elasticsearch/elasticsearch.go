package subscription_store_elasticsearch

import (
	"github.com/yezooz/api/connection/index/elasticsearch"
	"github.com/yezooz/common/config"
	"github.com/yezooz/common/helpers"
)

var log = helpers.GetLogger("subscription")

type SubscriptionStoreElasticsearch struct {
	Connection *elasticsearch.Elasticsearch
	CountLimit int64
}

func NewSubscriptionStoreElasticsearch() *SubscriptionStoreElasticsearch {
	config := config.LoadConfig()

	return &SubscriptionStoreElasticsearch{
		Connection: elasticsearch.NewElasticsearch(),
		CountLimit: config.API.CountLimit,
	}
}
