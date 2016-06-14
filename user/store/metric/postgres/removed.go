package user_store_metric_postgres

import (
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/metric/postgres"
)

func (m UserMetricPostgres) RemovedUser(user *model.User) {
	// General metrics
	m.metric = metric_postgres.NewPostgresMetric()
	m.metric.Dec("users")
	m.metric.Dec("users.active")

	m.metric.Inc("users.removed")

	// TODO: add JSON logging
	log.Infof("%s removed", user.Id)
}
