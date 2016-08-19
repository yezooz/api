package user_store_redis

import "bitbucket.org/epicglue/api/model"

func (cache UserStoreRedis) CleanupAfterUser(*model.User) error {
	return nil
}
