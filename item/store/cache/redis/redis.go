package item_store_redis

import (
	"github.com/yezooz/api/connection/key_value_store"
	"github.com/yezooz/api/connection/key_value_store/redis"
	"github.com/yezooz/common/helpers"
)

var log = helpers.GetLogger("redis")

type ItemStoreRedis struct {
	Connection key_value_store.KeyValueStore
}

func NewItemStoreRedis() *ItemStoreRedis {
	return &ItemStoreRedis{
		Connection: redis.NewRedis(),
	}
}
