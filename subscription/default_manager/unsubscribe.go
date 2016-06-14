package subscription_manager

import (
	"bitbucket.org/epicglue/common/model"
	"bitbucket.org/epicglue/item/data_source"
	"bitbucket.org/epicglue/item/default_manager"
	"fmt"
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

	return nil
}
