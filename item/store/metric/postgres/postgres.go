package item_store_metric_postgres

import (
	"github.com/yezooz/api/metric"
	"github.com/yezooz/common/helpers"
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
