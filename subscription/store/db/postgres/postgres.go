package subscription_store_postgres

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/connection/database"
	"github.com/yezooz/api/connection/database/postgres"
)

var log = helpers.GetLogger("item_store")

type SubscriptionStorePostgres struct {
	Connection database.Database
}

func NewSubscriptionStorePostgres() *SubscriptionStorePostgres {
	return &SubscriptionStorePostgres{
		Connection: postgres.NewPostgres(),
	}
}
