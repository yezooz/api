package item_store_cache

import "github.com/yezooz/api/worker/model"

type ItemStoreCache interface {
	AddTask(*worker_model.Task) error
	AddTasks([]*worker_model.Task) error
}
