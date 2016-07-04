package subscription

import (
	"github.com/yezooz/api/item/data_source"
	"github.com/yezooz/common/helpers"
	"github.com/yezooz/common/model"
)

// Managing Subscriptions

var log = helpers.GetLogger("subscription")

type SubscriptionManager interface {
	Subscribe(*model.Source, *model.ServiceProfile, string) (*model.Subscription, error)
	Unsubscribe(*model.UserSubscription) error

	Counters(*data_source.DataSource) map[string]uint64
	Subscriptions() (*ServiceList, error)
	UserSubscriptions() (*ServiceList, error)
}
