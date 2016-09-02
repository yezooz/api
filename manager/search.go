package manager

import (
	"bitbucket.org/epicglue/api/connection/index/elasticsearch"
	"bitbucket.org/epicglue/api/item/data_source"
	"bitbucket.org/epicglue/api/model"
)

// DefaultSearchManager is responsible for searching user's index
type DefaultSearchManager struct {
	es *elasticsearch.Elasticsearch
}

// NewDefaultSearchManager creates SearchManager with default Elasticsearch connection
func NewDefaultSearchManager() SearchManager {
	return &DefaultSearchManager{
		es: elasticsearch.NewElasticsearch(),
	}
}

// Search for an Item
func (m DefaultSearchManager) Search(ds *data_source.DataSource) ([]*model.Item, error) {
	panic("Not implemented")
}
