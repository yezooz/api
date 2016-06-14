package user_store_postgres

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/connection/database"
	"github.com/yezooz/api/connection/database/postgres"
)

var log = helpers.GetLogger("user")

type UserStorePostgres struct {
	Connection database.Database
}

func NewUserStorePostgres() *UserStorePostgres {
	return &UserStorePostgres{
		Connection: postgres.NewPostgres(),
	}
}
