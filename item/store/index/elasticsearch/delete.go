package item_store_elasticsearch

import (
	"github.com/yezooz/api/common/model"
)

func (i ItemStoreElasticsearch) Delete(user *model.User, itemId string) error {
	if err := i.connection.Delete(user.IndexName(), itemId); err != nil {
		return err
	}

	return nil
}
