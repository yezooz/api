package user_store_cache

import "bitbucket.org/epicglue/common/model"

type UserStoreCache interface {
	CreateEntriesForUser(*model.User) error
	CleanupAfterUser(*model.User) error
}
