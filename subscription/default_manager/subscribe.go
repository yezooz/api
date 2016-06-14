package subscription_manager

import (
	"bitbucket.org/epicglue/common/model"
)

func (m *DefaultSubscriptionManager) Subscribe(source *model.Source, serviceProfile *model.ServiceProfile, value string) (*model.Subscription, error) {
	sub, err := m.getDB().Subscribe(m.user, source, serviceProfile, value)

	if err != nil {
		return nil, err
	}

	m.getMetric().Subscribed(sub, m.user)

	return sub, nil
}
