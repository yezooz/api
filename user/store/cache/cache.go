package user_store_cache

import "github.com/yezooz/api/common/model"

type UserStoreCache interface {
	CreateEntriesForUser(*model.User) error
	CleanupAfterUser(*model.User) error
}
