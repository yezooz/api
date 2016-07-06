package postgres

import (
	"github.com/jinzhu/gorm"
	"github.com/yezooz/api/connection"
)

func NewPostgres() *gorm.DB {
	return connection.NewConnector().GetDB()
}
