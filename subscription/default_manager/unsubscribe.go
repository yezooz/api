package subscription_manager

import (
	"fmt"
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/item/data_source"
	"github.com/yezooz/api/item/default_manager"
)

func (m *DefaultSubscriptionManager) Unsubscribe(unSub *model.UserSubscription) error {
	if err := m.getDB().Unsubscribe(unSub); err != nil {
		return err
	}

	dataSource := &data_source.DataSource{}
	dataSource.SetKeyAndValue(data_source.PARAM_SUBSCRIPTION, fmt.Sprintf("%d", unSub.Id))

	itemManager := item_manager.NewDefaultItemManagerWithUser(unSub.User)
	itemManager.Delete(dataSource)

	m.getMetric().Unsubscribed(unSub)

	log.Info("%d unsubscribed from %s", m.user.Id, unSub.GetSubscription().GetSource().Name)

	return nil
}
