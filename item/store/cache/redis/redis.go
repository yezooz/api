package item_store_redis

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/connection/key_value_store"
	"bitbucket.org/epicglue/connection/key_value_store/redis"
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
