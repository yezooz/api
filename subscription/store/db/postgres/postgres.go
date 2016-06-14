package subscription_store_postgres

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/database"
	"bitbucket.org/epicglue/connection/database/postgres"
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
