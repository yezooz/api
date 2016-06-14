package subscription_store_elasticsearch

import (
	"github.com/Sirupsen/logrus"
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/item/data_source"
	"time"
)

func (m SubscriptionStoreElasticsearch) Count(user *model.User, ds *data_source.DataSource) int64 {
	start := time.Now()

	count := m.Connection.Count(user.IndexName(), ds.BuildSearchQuery(), m.CountLimit)

	log.WithFields(logrus.Fields{
		"ds":       ds.LogFields(),
		"user_id":  user.Id,
		"result":   count,
		"took":     time.Since(start),
		"took_str": time.Since(start).String(),
	}).Debug("Count")

	return count
}
