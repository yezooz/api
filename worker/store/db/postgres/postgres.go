package store_db_postgres

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/connection/database"
	"github.com/yezooz/api/connection/database/postgres"
	"github.com/yezooz/api/worker/model"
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
