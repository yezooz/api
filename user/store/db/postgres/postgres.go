package user_store_postgres

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/database"
	"bitbucket.org/epicglue/connection/database/postgres"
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
