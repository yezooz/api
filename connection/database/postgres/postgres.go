package postgres

import (
	"gitlab.com/epicglue/api/connection"
	"github.com/jinzhu/gorm"
)

func NewPostgres() *gorm.DB {
	return connection.NewConnector().GetDB()
}
