package subscription_store_elasticsearch

import (
	"bitbucket.org/epicglue/common/config"
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/index/elasticsearch"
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
