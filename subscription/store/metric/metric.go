package subscription_store_metric

import "github.com/yezooz/api/common/model"

type SubscriptionStoreMetric interface {
	FetchedSubscriptions()
	FetchedUserSubscriptions(*model.User)
	FetchedCounters(*model.User)

	Subscribed(*model.Subscription, *model.User)
	Unsubscribed(*model.UserSubscription)
}
