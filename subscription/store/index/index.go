package subscription_store_index

import (
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/item/data_source"
)

type SubscriptionStoreIndex interface {
	Count(*model.User, *data_source.DataSource) int64
}
