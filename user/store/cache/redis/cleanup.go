package user_store_redis

import "github.com/yezooz/api/common/model"

func (cache UserStoreRedis) CleanupAfterUser(*model.User) error {
	return nil
}
