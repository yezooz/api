package subscription_store_index

import (
	"bitbucket.org/epicglue/common/model"
	"bitbucket.org/epicglue/item/data_source"
)

type SubscriptionStoreIndex interface {
	Count(*model.User, *data_source.DataSource) int64
}
