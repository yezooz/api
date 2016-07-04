package item_store_postgres

import (
	"github.com/yezooz/api/connection/database"
	"github.com/yezooz/api/connection/database/postgres"
	"github.com/yezooz/common/helpers"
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
