package manager

import (
	"bitbucket.org/epicglue/api/connection/database/postgres"
	"bitbucket.org/epicglue/api/model"
	"github.com/jinzhu/gorm"
)

// DefaultItemManager manages items using provided database connection
type DefaultItemManager struct {
	db *gorm.DB
}

// NewDefaultItemManager provides default connection
func NewDefaultItemManager() ItemManager {
	return &DefaultItemManager{
		db: postgres.NewPostgres(),
	}
}

// Add creates new Item and stores it
func (m DefaultItemManager) Add(user *model.User, item *model.Item) (*model.Item, error) {
	panic("Not implemented")
}

// Update modifies Item
func (m DefaultItemManager) Update(user *model.User, itemID int64, item *model.Item) (*model.Item, error) {
	panic("Not implemented")
}

// Delete removes an item
func (m DefaultItemManager) Delete(user *model.User, itemID int64) error {
	panic("Not implemented")
}
