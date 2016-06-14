package user_store_metric_postgres

import (
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/metric/postgres"
)

func (m UserMetricPostgres) AddedUser(user *model.User) {
	// General metrics
	m.metric = metric_postgres.NewPostgresMetric()
	m.metric.Inc("users")
	m.metric.Inc("users.active")

	// TODO: add JSON logging
	log.Infof("%d registered", user.Id)
}
