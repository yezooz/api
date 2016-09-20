package store_index_elasticsearch

import (
	"gitlab.com/epicglue/api/connection/index"
	"gitlab.com/epicglue/api/connection/index/elasticsearch"
	"gitlab.com/epicglue/api/helpers"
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
