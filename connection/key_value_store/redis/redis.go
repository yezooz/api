package redis

import (
	"github.com/garyburd/redigo/redis"
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/connection"
	"github.com/yezooz/api/connection/key_value_store"
)

var log = helpers.GetLogger("redis")

type Redis struct {
	cache *connection.CacheConnection
}

func NewRedis() key_value_store.KeyValueStore {
	return &Redis{
		cache: connection.NewConnector().GetCache(),
	}
}

func (r Redis) get() redis.Conn {
	return r.cache.Get()
}

func (r Redis) release(connection redis.Conn) {
	r.cache.Release(connection)
}
