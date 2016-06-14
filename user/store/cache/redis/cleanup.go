package user_store_redis

import "bitbucket.org/epicglue/common/model"

func (cache UserStoreRedis) CleanupAfterUser(*model.User) error {
	return nil
}
