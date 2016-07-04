package store_index_elasticsearch

import (
	"github.com/yezooz/api/connection/index"
	"github.com/yezooz/api/connection/index/elasticsearch"
	"github.com/yezooz/common/helpers"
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
