package store_index_elasticsearch

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/connection/index"
	"github.com/yezooz/api/connection/index/elasticsearch"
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
