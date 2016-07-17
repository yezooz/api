package subscription_store_postgres

import (
	"github.com/jinzhu/gorm"
	"github.com/yezooz/api/connection/database/postgres"
	"github.com/yezooz/common/helpers"
)

var log = helpers.GetLogger("item_store")

type SubscriptionStorePostgres struct {
	Connection *gorm.DB
}

func NewSubscriptionStorePostgres() *SubscriptionStorePostgres {
	return &SubscriptionStorePostgres{
		Connection: postgres.NewPostgres(),
	}
}
