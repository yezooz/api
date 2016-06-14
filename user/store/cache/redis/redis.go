package user_store_redis

import (
	"github.com/yezooz/api/connection/key_value_store"
	"github.com/yezooz/api/connection/key_value_store/redis"
)

type UserStoreRedis struct {
	Connection key_value_store.KeyValueStore
}

func NewUserStoreRedis() *UserStoreRedis {
	return &UserStoreRedis{
		Connection: redis.NewRedis(),
	}
}
