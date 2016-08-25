package manager

import (
	"bitbucket.org/epicglue/api/connection/database/postgres"
	"bitbucket.org/epicglue/api/model"
	"github.com/jinzhu/gorm"
)

type DefaultItemManager struct {
	db *gorm.DB
}

func NewDefaultItemManager() DataManager {
	return &DefaultItemManager{
		db: postgres.NewPostgres(),
	}
}

func (m DefaultItemManager) Add(user *model.User, item *model.Item) error {
	panic("Not implemented")
}

func (m DefaultItemManager) Update(user *model.User, itemId int64, item *model.Item) error {
	panic("Not implemented")
}

func (m DefaultItemManager) Delete(user *model.User, itemId int64) error {
	panic("Not implemented")
}
