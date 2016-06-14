package subscription

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/common/model"
	"bitbucket.org/epicglue/item/data_source"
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
