package postgres

import (
	"database/sql"
	"github.com/yezooz/api/connection"
	"github.com/yezooz/api/connection/database"
)

type Postgres struct {
	Connection *sql.DB
}

func (db Postgres) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return db.Connection.Query(query, args...)
}

func (db Postgres) QueryRow(query string, args ...interface{}) *sql.Row {
	return db.Connection.QueryRow(query, args...)
}

func (db Postgres) Exec(query string, args ...interface{}) (sql.Result, error) {
	return db.Connection.Exec(query, args...)
}

func NewPostgres() database.Database {
	return &Postgres{
		Connection: connection.NewConnector().GetDB(),
	}
}
