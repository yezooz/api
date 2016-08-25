package manager

import (
	"bitbucket.org/epicglue/api/connection/index/elasticsearch"
	"bitbucket.org/epicglue/api/item/data_source"
	"bitbucket.org/epicglue/api/model"
)

type DefaultSearchManager struct {
	es *elasticsearch.Elasticsearch
}

func NewDefaultSearchManager() DataManager {
	return &DefaultSearchManager{
		es: elasticsearch.NewElasticsearch(),
	}
}

func (m DefaultSearchManager) Search(ds *data_source.DataSource) ([]*model.Item, error) {
	panic("Not implemented")
}
