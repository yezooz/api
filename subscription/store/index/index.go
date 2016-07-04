package subscription_store_index

import (
	"github.com/yezooz/api/item/data_source"
	"github.com/yezooz/common/model"
)

type SubscriptionStoreIndex interface {
	Count(*model.User, *data_source.DataSource) int64
}
