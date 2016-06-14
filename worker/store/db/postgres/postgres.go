package store_db_postgres

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/database"
	"bitbucket.org/epicglue/connection/database/postgres"
	"bitbucket.org/epicglue/worker/model"
)

var log = helpers.GetLogger("worker_store")

type PostgresStore struct {
	Connection database.Database
}

func NewPostgresStore() *PostgresStore {
	return &PostgresStore{
		Connection: postgres.NewPostgres(),
	}
}

func NewTestPostgresItemStore() *PostgresStore {
	// TODO: connect to test db, provision if needed
	return &PostgresStore{
		Connection: postgres.NewPostgres(),
	}
}

func (db PostgresStore) ItemsToProcess(tasks chan *worker_model.Task, params ...int) {
	panic("Doesn't work with Postgres")
}
