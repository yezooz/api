package subscription_store_metric_postgres

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/metric"
)

var log = helpers.GetLogger("metric")

type SubscriptionMetricPostgres struct {
	metric metric.Metric
}

func NewSubscriptionMetricPostgres() *SubscriptionMetricPostgres {
	return &SubscriptionMetricPostgres{
		metric: nil,
	}
}
