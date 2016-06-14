package subscription_store_redis

import (
	"github.com/yezooz/api/connection/key_value_store"
	"github.com/yezooz/api/connection/key_value_store/redis"
)

type SubscriptionStoreRedis struct {
	Connection key_value_store.KeyValueStore
}

func NewSubscriptionStoreRedis() *SubscriptionStoreRedis {
	return &SubscriptionStoreRedis{
		Connection: redis.NewRedis(),
	}
}
