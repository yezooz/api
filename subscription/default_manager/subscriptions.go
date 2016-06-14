package subscription_manager

import (
	"bitbucket.org/epicglue/subscription"
)

func (m *DefaultSubscriptionManager) Subscriptions() (*subscription.ServiceList, error) {
	services, err := m.getDB().Subscriptions()

	m.getMetric().FetchedSubscriptions()

	return services, err
}

func (m *DefaultSubscriptionManager) UserSubscriptions() (*subscription.ServiceList, error) {
	services, err := m.getDB().SubscriptionsForUser(m.user)

	m.getMetric().FetchedUserSubscriptions(m.user)

	return services, err
}
