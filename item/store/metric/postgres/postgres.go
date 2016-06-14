package item_store_metric_postgres

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/metric"
)

var log = helpers.GetLogger("item_metric")

type ItemMetricPostgres struct {
	metric metric.Metric
}

func NewItemMetricPostgres() *ItemMetricPostgres {
	return &ItemMetricPostgres{
		metric: nil,
	}
}
