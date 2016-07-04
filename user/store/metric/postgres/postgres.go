package user_store_metric_postgres

import (
	"github.com/yezooz/api/metric"
	"github.com/yezooz/common/helpers"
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
