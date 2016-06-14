package item_store_postgres

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/database"
	"bitbucket.org/epicglue/connection/database/postgres"
)

var log = helpers.GetLogger("item_store")

type ItemStorePostgres struct {
	connection database.Database
}

func NewItemStorePostgres() *ItemStorePostgres {
	return &ItemStorePostgres{
		connection: postgres.NewPostgres(),
	}
}
