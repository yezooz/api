package user_store_metric_postgres

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/metric"
)

var log = helpers.GetLogger("metric")

type UserMetricPostgres struct {
	metric metric.Metric
}

func NewUserMetricPostgres() *UserMetricPostgres {
	return &UserMetricPostgres{
		metric: nil,
	}
}
