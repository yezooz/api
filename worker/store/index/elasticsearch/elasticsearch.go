package store_index_elasticsearch

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/index"
	"bitbucket.org/epicglue/connection/index/elasticsearch"
)

var log = helpers.GetLogger("process_store")

type ElasticsearchStore struct {
	Connection index.Index
}

func NewElasticsearchIndexStore() *ElasticsearchStore {
	return &ElasticsearchStore{
		Connection: elasticsearch.NewElasticsearch(),
	}
}
