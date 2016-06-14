package item_store_db

import (
	"github.com/yezooz/api/common/model"
)

type ItemStoreDB interface {
	Glue(*model.User, []string) error
	Unglue(*model.User, []string) error

	Read(*model.User, []string) error
	Unread(*model.User, []string) error

	Delete(*model.User, []string) error
}
